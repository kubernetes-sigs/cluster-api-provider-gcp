# Writing Webhooks

In CAPG we make use of [Admission
Webhooks](https://kubernetes.io/docs/reference/access-authn-authz/extensible-admission-controllers/#what-are-admission-webhooks)
to validate, before reconciliation, whether the values passed for objects we own are sensible. However, writing code for
webhooks can be very tedious as often you find yourself repeating very similar logic over and over again. Not only that
but independent implementations could disagree subtly on concepts like immutability. To resolve these problems CAPG has
implemented a webhook helper library so that many of these concerns are taken away from developers, and they can simply
express their webhooks by calling helper functions. This documentation explains how that library works and its
consequences when extending (or building new) webhooks for validation.

## The Library Model

<aside class="note warning">

*Some of the functionality here was previously implemented by the `ValidateImmutable` function, but we're actively
migrating away from that. `ValidateImmutable` should be considered deprecated and this new approach used instead.*

</aside>

The [library](https://github.com/kubernetes-sigs/cluster-api-provider-gcp/blob/main/util/webhook/manager.go) consists of
a `Manager` that is instantiated per request and runs a list of `Stage`s that are specified per webhook. A `Stage` is an
interface that specifies each stage has a `Changed` function that describes when the Stage considers an object to have
changed, and a `Run` function that executes the stage. This contract is then implemented by `Field` which calls out to
functions from the Kubernetes library to implement `Changed` and `Run` calls the `check` function the field supplies.
Package level functions like `Immutable` provide the `check` closure by instantiating `Field`.

This may sound like a lot of different layers, but this abstraction allows authors to actually write less! This also
allows authors to peel back the layers when necessary, if they need more custom implementations, while providing a paved
path that is much easier. It's best to see this by example:

```go
func Immutable[T any](path *field.Path, oldVal, newVal T) Stage {
	return Field(path, oldVal, newVal,
		func(ctx context.Context, op operation.Operation, path *field.Path, newVal, oldVal T) Result {
			return Result{Errors: validate.Immutable(ctx, op, path, newVal, oldVal)}
		})
}
```

In the above example we're declaring that the field at path `path` should be immutable (i.e. not change) between
`oldVal` and `newVal` both of which are of a type `T`. We do this by reusing Kubernetes' `apimachinery` checks from the
`validate` library. This can then be used when writing a webhook like so:

```go
func (*GCPManagedCluster) ValidateUpdate(ctx context.Context, old, r *GCPManagedCluster) (admission.Warnings, error) {
    manager := webhookutils.NewManager(ctx, operation.Operation{Type: operation.Update}, expinfrav1.GroupVersion.WithKind("GCPManagedCluster").GroupKind(), r)

    stages := []webhookutils.Stage{
        webhookutils.Immutable(field.NewPath("spec", "clusterName"), old.ClusterName, r.ClusterName),
    }
    return manager.Run(ctx, stages...)
}

```

So this enforces that the field `spec.clusterName` on the `GCPManagedCluster` CustomResource cannot be changed. As you
can see, the expectation on the author is now much less, as lots of the subtlety and complexity is absorbed into the
library itself. For a full example of a webhook written in this style see [`GCPManagedControlPlaneTemplate`'s
Webhook](https://github.com/kubernetes-sigs/cluster-api-provider-gcp/blob/main/exp/webhooks/gcpmanagedcontrolplanetemplate_webhook.go).

## Semantics

As stated above, one of the issues with the previous generation of hand-rolled webhooks was their semantics were
inconsistent. With the library semantics are now centralized which enables us to codify the semantics we want in one
place, and list them. So the semantics for the library functions are as follows:

1. `Immutable` means values cannot change. This also means that going from unset to set is banned
2. `nil` means unset for pointer values
3. `Changed` is implemented by the `equality.Semantic.DeepEqual` function, so `nil` and empty collections are equal.
  This is in-keeping with how core Kubernetes implements notions of equality
4. On update, only changed stages run, on create, everything runs. This means we implement
  [ratcheting](https://kubernetes.io/docs/tasks/extend-kubernetes/custom-resources/custom-resource-definitions/#validation-ratcheting)
  so fields that have values that would fail to validate against newer webhooks, are retained until that field is
  touched at which point it must be corrected.
5. Warnings are returned alongside errors in the `Result` object
6. Errors are formed from `NewInvalid` which returns a 422, if whole specs are in play (not single values) we also
  return a `diff` so it's easy for users to see what's wrong in the same way CAPI does.

## Writing a Webhook

The process of writing a new webhook (for a new CustomResource type or one that doesn't have one yet) is now very easy.
You simply build the manager inside the `ValidateX` function the webhooks need by passing in `ctx`, the kind of
`Operation` being performed (`create` or `update`), the `GroupKind` and the object itself.

You then define the stages you want to run as a list of `Stage`s and then return `manager.Run(ctx, stages...)`. To see
the stages on offer head to
[`stages.go`](https://github.com/kubernetes-sigs/cluster-api-provider-gcp/blob/main/util/webhook/stages.go).

There are a few points worth remembering:
- When defining a `Stage` make sure to pass the field you want to check to `oldVal`, `newVal` not the entire object.
- Make sure to pass nested optional fields nil-safely. If the parent could possibly be `nil` you need to check that
  upfront.
- An object passed to a `Stage` *cannot* have unexported fields or `Changed` will panic inside `Run()`.

### Custom Stages

It's worth noting that you can write a custom `Stage` if you need to validate something that's outside what the library
offers, by using `Field` directly. For example:

```go
func secondaryRangeNameStage(path *field.Path, name *string, useIPAliases bool, cidrBlock string) webhookutils.Stage {
	return webhookutils.Field(path, nil, name,
		func(_ context.Context, _ operation.Operation, path *field.Path, newVal, _ *string) webhookutils.Result {
			return webhookutils.Result{Errors: validateSecondaryRangeName(newVal, useIPAliases, cidrBlock, path)}
		})
}
```

This calls a new function `validateSecondaryRangeName` to ensure that the name passed into the function satisfies some
particular properties. As `Field` takes an arbitrary closure, you can pass anything that eventually returns a `Result`
object. For more on this see
[`ValidateCreate`](https://github.com/kubernetes-sigs/cluster-api-provider-gcp/blob/main/exp/webhooks/gcpmanagedcontrolplanetemplate_webhook.go)
in `GCPManagedControlPlaneTemplate`'s Webhook.

### Testing

Testing webhooks is very similar to other kinds of testing but there are a few things to bear in mind:

- Make sure you're testing functionality specific to the webhook, especially custom Stages
- Suites that run with `envtest` are the only place the `dry-run` path is exercised so ensure any new webhooks are
  exercised there.
- Make sure you're not asserting against the wording of error messages, rather over what can be observed in the objects
  that are returned

## Extending The Library (Adding a Stage)

It may be that you want to define a new package level function because you're extending the library to add functionality
that other users might find useful (this is highly encouraged!). In that case you'll need to add a new package level
function to `stages.go` that uses `Field` with a check.

A good pattern to follow is to define a custom check (if the library doesn't contain what you need) and then if you find
yourself writing the same custom check multiple times, consider adding it to the library.

## Topology Dry-Runs

<aside class="note warning">

*We're currently migrating away from the old decorator approach we used for this feature with `TopologyDryRunAware` this
represents the new, and recommended way of implementing this now*

</aside>

Another advantage of using the `Manager` (or the library approach) is that you get support for [Topology
Dry-Run](https://cluster-api.sigs.k8s.io/reference/api/labels-and-annotations.html#supported-annotations) requests built
in.

These requests are sent by the Topology Controller, when using `ClusterClass` to simulate a change before actually
applying it. When using the library the `Manager` detects the dry-run request from the request and annotation and then
runs every `Stage` with a `Create` operation as the feature demands. This has the consequence that any custom check
written with an `op.Type == operation.Update` conditional takes the `Create` branch.

## Known Edge-Cases

As with all software, there are some known edge-cases that can trip you up, these are documented here.

### Significance Of The Empty List

At present, using library functions, webhooks will not distinguish between a field being set to `nil` and a field being
set to `[]`. We have not, so far, found this to be a problem. In the future, if this is no longer the case, open an
issue on the repo, and we'll see what we can do.
