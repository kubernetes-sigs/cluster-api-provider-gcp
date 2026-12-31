---
title: CAPG CI Strategy
authors:
  - "@jonathanrainer"
reviewers: []
creation-date: 2026-11-28
last-updated: 2026-11-29
status: provisional
see-also:
  - https://github.com/kubernetes-sigs/cluster-api-provider-gcp/issues/1156
  - https://github.com/kubernetes-sigs/cluster-api-provider-gcp/issues/1053
replaces: []
superseded-by: []
---

# CAPG CI Strategy

## Table of Contents

<!-- START doctoc generated TOC please keep comment here to allow auto update -->
<!-- DON'T EDIT THIS SECTION, INSTEAD RE-RUN doctoc TO UPDATE -->

- [Glossary](#glossary)
- [Summary](#summary)
- [Motivation](#motivation)
  - [Goals](#goals)
  - [Non-Goals/Future Work](#non-goalsfuture-work)
- [Proposal](#proposal)
  - [Adopting CAPI E2E Specs](#adopting-capi-e2e-specs)
  - [Templates](#templates)
  - [Environment](#environment)
    - [`image-builder` Resilience](#image-builder-resilience)
  - [Job Policy](#job-policy)
    - [Tier 1](#tier-1)
    - [Tier 2](#tier-2)
    - [Tier 3](#tier-3)
    - [Implementing The Tiers](#implementing-the-tiers)
    - [Release Branches](#release-branches)
    - [Alerting](#alerting)
  - [Upstream Asks](#upstream-asks)
    - [`MachinePoolSpec` changes](#machinepoolspec-changes)
    - [`getServerAddr` override](#getserveraddr-override)
    - [`image-builder` Resilience Changes](#image-builder-resilience-changes)
  - [Sequencing \& Summary](#sequencing--summary)
  - [Risks and Mitigations](#risks-and-mitigations)
- [Alternatives](#alternatives)
- [Conclusion](#conclusion)
- [Implementation History](#implementation-history)

<!-- END doctoc generated TOC please keep comment here to allow auto update -->

## Glossary

* **Spec** - A Ginkgo test body that decides what is to be tested.
* **Flavour** - A template that decides what is deployed. A spec runs against a flavour.

## Summary

Our suite of CI tools has evolved over the course of time. In the same way as the code it tests, CI suites are due
periodic refactors to ensure they align with what's desired of them, not just what they can do. Our current CI has
reached this point, while providing a lot of confidence and good signal, it is somewhat uneven with our per-PR tests
very well understood, while our conformance suite is much less so, for example. As such, we should align CAPG's CI
behaviour around a few key principles:

1. Every shipped template, and every CAPG-owned behaviour is exercised by something that runs regularly.
2. We default to using CAPI's exported tests and only "roll our own" if the behaviour to be validated is specific to
   CAPG.

This has a number of practical consequences, but overall this brings us in line with other providers while reducing the
need for us to maintain more custom code than we need. The rest of the proposal will lay out the exact details of
adhering to these principles.

## Motivation

As stated above, there is no sense in which our CI setup is "bad", we run a lot of tests, and especially with the
expansion into GKE testing in the recent past we have more coverage than ever before. That said, there are a few gaps
that have been allowed to persist for a long time, for example:

* As per issue [1156](https://github.com/kubernetes-sigs/cluster-api-provider-gcp/issues/1156), and additionally the
  internal-LB specs, we have tests that have been skipped or commented out for a long time that persist in the codebase
* Due to not testing our user templates there have been issues with [not including
  CCMs](https://github.com/kubernetes-sigs/cluster-api-provider-gcp/pull/1794), and issues with the `releaseChannel`
  value for Autopilot that have gone undetected for a long time
* Finally, our position on release-branch testing is somewhat unclear as `release-1.13` pre-submits target the wrong
  branch etc.

Not only this but we also maintain a large volume of our own hand-rolled test code rather than pulling in tests from
CAPI on a regular basis (we do have `capi_test.go` but it's only run manually and has been run twice in the last 60 days
and both failed). This puts us out of step with the vast majority of other providers who run the tests regularly and run
more of them than we do, as the matrix below shows:

*In the matrix below 'c' means it exists but is commented out, this comparison was made on 28/11/2026 against CAPI 1.14.4*

| Spec | CAPG | CAPA | CAPZ | CAPV | CAPO | Peers |
|------|------|------|------|------|------|-------|
| QuickStartSpec | Y (x2: plain, ClusterClass; manual-only job) | Y | Y | Y | Y | 4/4 |
| ClusterctlUpgradeSpec | - | Y | Y | Y | Y | 4/4 |
| ClusterUpgradeConformanceSpec | Y (x2, `SkipConformanceTests`; manual-only job) | Y | Y | Y | - | 3/4 |
| MachineDeploymentRemediationSpec | - | Y | Y | - | Y | 3/4 |
| ClusterClassChangesSpec | - | Y | - | Y | - | 2/4 |
| MachinePoolSpec | - | Y | Y | - | - | 2/4 |
| SelfHostedSpec | - | Y | - | - | Y | 2/4 |
| AutoscalerSpec | - | - | - | Y | Y | 2/4 |
| K8SConformanceSpec | - (hand-rolled `conformance_test.go`) | - | - | Y | - | 1/4 |
| NodeDrainTimeoutSpec | - | - | c | Y | - | 1/4 |
| KCPAndMachineDeploymentRolloutSpec | - | - | Y | - | - | 1/4 |
| MachineDeploymentScaleSpec | - | - | Y | - | - | 1/4 |
| ClusterClassRolloutSpec | - | - | - | Y | - | 1/4 |
| ClusterInPlaceUpdateSpec | - | - | - | Y | - | 1/4 |
| ClusterUpgradeWithRuntimeSDKSpec | - | - | - | Y | - | 1/4 |
| KCPInfraAdoptionSpec | - | - | - | Y | - | 1/4 |
| ScaleSpec | - | - | - | Y | - | 1/4 |
| KCPRemediationSpec | c (commented out, #1156) | - | - | - | - | 0/4 |
| ClusterDeletionSpec | - | - | - | - | - | 0/4 |
| KCPAdoptionSpec | - | - | - | - | - | 0/4 |
| KubeadmJoinOldNodesSpec | - | - | - | - | - | 0/4 |

Clearly not all these tests will be relevant to every provider, but we could certainly start to use more of these tests
and cut down on hand-rolled logic, while also becoming a better citizen in Cluster API provider community.

All this together shows a huge opportunity to take a sober look at our current CI setup, ask what we want of it, and 
then create a suite that is tailored to our needs.

### Goals

- Move our E2E runs to a "tiered" policy that matches our peer providers
- Re-organize our CI, such that everything we ship to users is tested as shipped
- Adopt CAPI tests wherever they prove something about the provider and only write CAPG specs where the behaviour is
  specific to CAPG
- Remove the "management-cluster" wall that prevents several of the tests working
- Fix our alerting such that emails of failures go to the correct people, and Slack alerts exist
- Ensure our tests are resilient to `image-builder` failures via some mechanism

### Non-Goals/Future Work

- Adding every test even if it's not relevant to us
- Changing/updating the release process for CAPG
- Adding lots of new tests for the sake of tests

## Proposal

As stated above we want to align our testing around the principles outlined in the [Summary section](#summary), so how
do we move towards that? The next sections will take us through the concrete actions to be performed as well as how
these actions might be sequenced in order to achieve our goals

### Adopting CAPI E2E Specs

As stated in the second principle we should be adopting CAPI E2E specs where we can and only rolling our own if it's
necessary to prove something specific about CAPG. We should apply that policy retrospectively to the testing we
currently have, which would lead to the following set of changes:

* Take `QuickStartSpec` and `ClusterUpgradeConformanceSpec` and promote them to the main E2E tests
* Add to that `ClusterctlUpgradeSpec`, `MachineDeploymentRemediationSpec`, `ClusterClassChangesSpec`,
  `K8SConformanceSpec`, `MachinePoolSpec`, `SelfHostedSpec`, `NodeDrainTimeoutSpec`,
  `KCPAndMachineDeploymentRolloutSpec`, `MachineDeploymentScaleSpec` and `KCPRemediationSpec` (see Environment Section)
* Other CAPI tests can be ignored because they are not relevant to our use-case but can be added later if CAPG changes
  such that they are

Having adopted these new tests we can reshape what we currently have to use them more: the vast majority of our non-GKE
tests could utilize `QuickStartSpec` plus some custom assertions, and our GKE tests can use `MachinePool` ([see
later](#machinepoolspec-changes)). This fulfils our goal of reducing the code we maintain as a provider and outsourcing
that to the CAPI tests.

Some specs will be retained, particularly the ones that relate to GCP specific behaviour, like firewalls, GKE Fleet
Registration etc.

### Templates

Alongside changing the tests we run we should also change how our templates work. At present, we essentially maintain
two different sets of templates, one in the root [templates](../../templates) directory, which is shipped to users, and
one in [infrastructure-gcp](../../test/e2e/data/infrastructure-gcp) that we use for E2E tests. As shown above, this has
caused drift between these two, which has led to our user-facing templates going stale.

Instead of this we should have a single source of templates (the `templates` folder) and utilize Kustomize, with one
base per topology, to generate the actual templates we need. This means we can define the templates as Kustomize
overlays rather than as whole new templates that need all the boilerplate copying over every time. Further, we can
generate the E2E templates that we need, and gitignore them so, while committing our user facing templates and adding a
CI check to ensure they remain in sync. This has the added benefit that we can ensure that the templates we ship to
users work because we'll be using the same ones for E2E testing that we do for our users. The principle we can apply
here is we want to make sure E2E tests run the shipped "bytes" and environment specific config is abstracted into
variables with safe defaults. This includes GKE, superseding the decision made in
[1794](https://github.com/kubernetes-sigs/cluster-api-provider-gcp/pull/1794) to keep GKE flavours out.

We should not remove `infrastructure-gcp` entirely, however. It's certainly the case that we may need very specific,
non-user facing templates that are a specific shape and so this is where those should go. If we do this then that means
`infrastructure-gcp` becomes a place to extend our testing rather than a shadow source that needs to be kept up to date.

### Environment

One of the other issues with our E2E tests (in particular the `KCPRemediationSpec` and the commented out internal LB
tests) is that they require connectivity back from the Workload Cluster to the Management Cluster. Due to our test's
Management Cluster being an ephemeral KinD cluster and our Workload Cluster being powered by GCE VMs this is very
difficult to orchestrate.

However, if we segregate these tests out we can, instead of a KinD cluster, use a GKE cluster as the Management Cluster.
This would require a small amount of "glue code", however it may also be possible to remove this glue code entirely, see
[Upstream Asks](#getserveraddr-override). This means that the management cluster is then inside the same VPC as the
workload clusters and therefore gets the connectivity required for free, rather than arranging something so that the
workload clusters can call back to KinD.

Whether splitting these tests manifests as a separate CI job, or some use of Ginkgo tagging, is not yet well understood
and immediately following this proposal would be a spike to establish the viability of this approach. This is also
important because it requires some extra plumbing to get the CAPG controller images into the management cluster but this
will be dealt with during the spike.

All that said, the principle of being able to accommodate tests that require this connectivity lets us execute tests
that have been unable to run for a long time. In the absolute worst case we should document this as a known limitation
so that future maintainers do not keep "stubbing their toes" on this issue.

#### `image-builder` Resilience

In addition to this broader work we should also look into insulating ourselves more from `image-builder` failures, we've
seen in the recent past that a failure in the nightly `image-builder` build can take our E2E tests offline and block
merging. There are some things we could do to make this better upstream (see [Upstream
Asks](#image-builder-resilience-changes)) but we could also take control of our own destiny. If we utilize the work done
on [Flatcar](https://github.com/kubernetes-sigs/cluster-api-provider-gcp/pull/1791) we can provide a fallback position
if the `image-builder` image isn't available. Clearly this is not desirable forever, and we should alert on failures in
`image-builder`, but it would mean we could keep our CI going even if there are problems. It could be argued this 
could lead to false confidence but since our periodic tests would rely on `image-builder` it's highly unlikely that a
regression, in only tests based on the Ubuntu images would persist for long.

### Job Policy

So with all of the above changes in mind, we then turn to the somewhat thorny issue of what runs when and where. To
resolve this I propose that we use the language of flavours and frequencies to define three tiers of testing, and then 
we can slot each of specs into these tiers. So:

#### Tier 1

Tier 1 tests should run on all PRs at all times, except any end-to-end tests that are path-filtered so they only run for
code changes. Specifically we should run (from our current set of PR checks):

- `build`
- `test`
- `make`
- `verify`
- `apidiff`
- `verify-templates` - The new job that checks the templates that are git-controlled match the ones that are created
  when you apply Kustomize to the bases/overlays in the repo

Then we should define a small subset of our current E2E tests as blocking, specifically `QuickStartSpec` on the
`cluster-template.yaml` default flavour and what's currently called `Creating a GKE cluster without autopilot` for GKE.
Both of these exercise the core of behaviour the provider offers by exercising create, scale and delete. As stated above
these should be path-filtered so docs-only changes don't hit them.

#### Tier 2

Tier 2 then is a superset of Tier 1, in that it runs all the flavours through the same set of tests as above (delegating
to the managed or self-managed version as appropriate). This would only be triggered when the `templates` folder is
modified, or could be triggered manually on a PR if necessary.

#### Tier 3

Tier 3 then encompasses all of the other specs that we described as adopting above as well as the CAPG specific tests
that we can't port to CAPI tests. These would further divide into frequencies of testing, so:

- **Every 12 Hours** - Conformance Tests (`K8SConformanceSpec`)
- **Every Week** - `SelfHostedSpec`, `NodeDrainTimeoutSpec`, `KCPAndMachineDeploymentRolloutSpec` and
  `MachineDeploymentScaleSpec`. These are drawn out because they are expensive to run so a weekly cadence suits. In
  addition to this we should run the full set of tests from Tier 2.
- **Every Day** - All the other adopted specs including the ones that require a GKE management cluster.

The CAPG specific specs (firewall rules, GKE services etc.) will slot into these frequency bands as appropriate. Most
likely they'll add to the daily set as none require multiple clusters, however the option to do this remains open in the
future.

#### Implementing The Tiers

With the tiers now defined we can turn to implementation, these should be implemented as Ginkgo tags on the repo, and we
should use them to generate documentation that describes the tiers and where each spec sits. This provides a single
source of truth for what tests sit in what Tier and stops documentation going stale against the existing testing setup.

#### Release Branches

All the above relates to standard branches, however we also need to account specifically for dealing with release
branches. At present, we run `build`, `test` and `conformance` against each supported release branch. I propose we
continue this but further expand to include the E2E tests that run in Tier 1 (`PR-Blocking`). This ensures that we keep
our supported branches conformant and compatible with our tests in case we need to do patch releases later on.

#### Alerting

Finally, we should consider alerting, at present we only have Testgrid alerts set up for failing periodic testing, and
the group it applies to does not contain many (if any) of the current active contributors to the project. I propose that
we change this alerting to target the new `sig-cluster-lifecycle-cluster-api-gcp-team@kubernetes.io` address as that is
more current and includes reviewers as well as maintainers.

I also propose that we invest in the Prow Slack reporter so that we get Slack alerts for failing periodic tests. To cut
down on noise we should make sure this only happens for failure or error (not for abort). We should also adopt an
approach of reducing the noise in these tests as much as possible by making it a policy to fix flaky tests rather than
say quarantining or ignoring them. If we do this the confidence in the signal stays high, and we have more robust tests
as a result.

### Upstream Asks

As has been alluded to above there are three upstream asks that could simplify some of the asks above. I include these
here, even though they are not hard pre-requisites to this proposal, to show how this simplification could be achieved.

#### `MachinePoolSpec` changes

At present the vast majority of our GKE tests mirror the form of `MachinePoolSpec` tests, however we can't port them
directly without a key feature being added. Specifically, we need the ability to specify `ClusterctlVariables` to the
test, as `QuickStartSpec` does, this means we could set `GCP_SUBNET_NAME` and `GCP_SUBNET_CIDR` per spec as we do today.
Were that to be the case we could drop a large proportion of our custom GKE tests and align on this instead.

If this were not to be granted we could work round this with thin wrappers around the spec but `ClusterctlVariables`
would be much more preferable and not a huge amount of work to implement.

#### `getServerAddr` override

The second upstream ask would be to allow `getServerAddr` to be overridden, at the moment it's tailored to `kubeadm`
clusters (which of course GKE is not). In addition, it's a private function that looks for a specific ConfigMap in a
specific namespace (very much tailored towards the way CAPD works). If you were allowed to provide your own function
that did this we could easily call out to GCP to get the required data or look it up from other places in the cluster.

If this were not to be granted we could add extra plumbing code in our specs to orchestrate the creation of the
ConfigMap in the right namespace, so it is not essential. However, the correct solution is to override `getServerAddr` 
and again it's not an enormous amount of work to implement.

#### `image-builder` Resilience Changes

As stated above, we have been bitten recently by `image-builder` failures which cause our tests to fail for no fault of
their own. At the moment the image builder job deletes the existing nightly before it builds the new one, causing errors
if the build itself fails. It would be worth enquiring with the owning team as to that being relaxed, which would mean
removing the `packer` `-force` flag, so the new and old images exist concurrently until new one is ready to take over.

We also have the possibility of the Flatcar fallback, and improving the messaging from our resolvers to account for
this, but more resiliency fixes upstream would also benefit us enormously.

### Sequencing \& Summary

So, putting all this together, what does it amount to? We want to reshape our E2E tests to utilize more of the CAPI
specs, change the frequency and composition of our end-to-end tests in line with the tier system, and upgrade our 
alerting to make it more useful. But how would we roll all of this out?

I propose a phased approach, that ideally takes place within a single release window. If that's not possible we should
aim for the smaller goal of keeping all template changes within a single release window. This would consist of several
phases:

- **Phase 0:** Do the first few easy fixes (fix release-1.13's regex, periodic failure email group, Slack Reporter) and
  add the path-filtered gate for the E2E tests to existing PRs
- **Phase 1:** Add Ginkgo `[PR-Blocking]` labels to the current E2E specs plus promote `capi_test.go` to a daily
  periodic test
- **Phase 2:** Narrow down the `[PR-Blocking]` labels to just the set specified above
- **Phase 3:** Add the machinery for generating the templates (e.g. `make verify-templates`) and move the CI and small
  variations into overlays
- **Phase 4:** Add the ability to perform a Tier 2 test and wire it into PRs with a manual option
- **Phase 5:** Adopt the new CAPI specs and shrink down our existing tests to use the CAPI specs where possible, put the
  tests into the correct periodic jobs as they port
- **Phase 6:** Add the GKE management cluster tests and re-enable all the commented out tests
- **Phase 7:** Port all the other templates into overlays (including CNI, when that lands in
  [1855](https://github.com/kubernetes-sigs/cluster-api-provider-gcp/pull/1855))

In each phase we do the in-repo work first, before any Prow changes in the `test-infra` repo.

### Risks and Mitigations

There are a few risks that come with this proposal, mostly in the area of cost and length of time to do the ports.
Specifically we need to be careful that we don't massively increase our costs with respect to Boskos. Some increase is
to be expected as we're running more jobs, but moving around the jobs into the different tiers should spread this out so
we do not see huge, unsustainable increases.

Additionally, we should ensure that PR runtime does not creep up beyond what is acceptable. At present CI takes around 35
- 40 minutes per PR so we should keep that as the ceiling and hope to improve it, at least in the case of the average
PR.

There are also risks if the upstream asks do not get actioned for some time (or ever). In that case we have mitigations
for each, where we can add wrapper functions or extra glue code into our tests so that risk is relatively well
mitigated.

The final risk is that of time, i.e. what happens if we're in a half finished state by the time it comes time to cut the
next CAPG release. We can mitigate this by following our Phased plan as it doesn't ever leave the repo in a state where
the coverage is decreased. If necessary we can also descope slightly and focus on aligning the user facing templates
rather than our own test coverage. Our ideal should be that we don't cut a release while our E2E tests are
mid-transition, but we have levers we can pull if we end up in that situation.

## Alternatives

Some alternatives were considered for specific parts of the proposal but were ultimately rejected:

* Utilizing a KinD management cluster that ran on a GCE VM instead of a GKE Management Cluster - Orchestrating this is
  quite challenging as we have to ensure a VM is created that can access all that's required etc. It would avoid the
  issue of the `cluster-info` ConfigMap but requires us to own bootstrapping and setting up an independent VM.
* Keep hand copied E2E templates - Rejected due to wanting a single source of truth and wanting to avoid errors like we
  saw with the Autopilot template silently rotting
* Committing E2E outputs - Though CAPI will ignore them this just adds noise to the repo that we do not need, and it
  doesn't follow other provider's best practices.

At the level of the whole proposal however there is little alternative other than to carry on with the status-quo, which
is of course entirely reasonable and has good coverage. However, if we follow what's proposed we can get our CI into a
place where it's clear what piece provides what guarantee and is much easier to extend in future. Not only that but we
become much more conformant with the core CAPI and bring ourselves in line with our peers.

## Conclusion

CI, like code, can rot without periodic refactors, care and attention. We should take this opportunity to reshape our CI
for today rather than carrying the weight of years of decisions and changes. By being a better citizen of the CAPI
ecosystem and drawing near to other providers we ensure our CI stays relevant for the long term and can pick up
new tests and benefits as they are released to us.

## Implementation History

- [ ] 2026/11/29: Proposal Initial Publication
