# Microfrontends: App Shell Framework Decision (Qiankun)

**Date:** 2026-04-28  

## Decision

We will use **Qiankun** as the microfrontend orchestration framework for the **App Shell**, instead of integrating **single-spa** directly.

Qiankun is *based on* single-spa, but provides more out-of-the-box capabilities that match what we need for an enterprise-style multi-team UI:

- **HTML entry** loading model (consume a sub-app by URL like an iframe-style experience, but without iframes)
- **CSS isolation** to reduce style leakage between MFEs
- **JS sandboxing** to reduce global/window conflicts
- **Prefetching** to improve perceived navigation performance

References:
- Qiankun docs (features + “based on single-spa”): https://umijs.github.io/qiankun/guide/
- Qiankun home: https://qiankun.umijs.org/

## Why not single-spa (directly)

single-spa is a solid, widely used “router for microfrontends”. However, for this project we prefer the **higher-level platform features** Qiankun provides (sandboxing, style isolation, HTML-entry ergonomics, prefetching) so the App Shell has fewer custom cross-cutting concerns to implement and maintain.

### About the “single-spa is unmaintained / owner is dead” claim


What we *can* verify from the project’s own materials:

- The project is unmaintained as the owner has passed away.

Even if single-spa is active, the decision here is still to standardize on **Qiankun’s** API surface to reduce the amount of platform plumbing we need to build ourselves.

## Why not Piral

Piral is a capable microfrontend framework, but it is **React-centric**:

- The `piral` package depends on `react`, `react-dom`, and react-router packages: https://www.npmjs.com/package/piral
- Piral is commonly described as “React-based microfrontends” (Pilets + Piral instance): https://www.infoq.com/news/2021/06/piral-microfrontends/

Because this repo explicitly anticipates **mixed frontend technologies** (React + Vue today; potentially Angular later), we prefer a framework that is **technology-agnostic by design** and not anchored to a single view library.

## Why not Luigi (iframe-based approach)

Luigi is a mature framework, but its core model is centered around a **host container coordinating MFEs with cross-window messaging** and “sandbox rules for iframes”:

- Luigi README (postMessage + iframe sandboxing): https://github.com/luigi-project/luigi

Iframes can be appropriate for hard isolation, but they come with tradeoffs that don’t fit our goals for “single application” UX:

- higher integration friction (routing, deep linking, shared UI state, and consistent navigation)
- harder cross-MFE composition (e.g., shared layouts/components and seamless transitions)
- performance and memory overhead when multiple iframes are involved

Qiankun gives us most of the isolation benefits we care about (sandboxing + style isolation) while keeping everything in a single DOM/runtime model.

## Why not Webpack Module Federation (for now)

Module Federation is powerful, but it introduces **tight coupling via shared dependency graphs** and can become fragile when MFEs run **different framework versions**—especially for stateful “platform” libraries like Angular.

Module Federation explicitly provides configuration options to deal with version mismatches (SemVer negotiation, fallbacks, `singleton`, and `strictVersion`). In practice, this pushes us toward:

- forcing the shell + all Angular MFEs to align on compatible versions, or
- accepting risk (warnings / runtime mismatch) or hard-failing on mismatch (`strictVersion`)

Background reading (version negotiation + singleton/strictVersion behavior):
- https://www.angulararchitects.io/en/blog/getting-out-of-version-mismatch-hell-with-module-federation/

Given the likelihood of Angular version drift across independently shipped MFEs, and the operational burden of keeping shared framework versions in lockstep, we prefer Qiankun’s stronger runtime isolation model for this project’s initial architecture.

## Consequences

- The App Shell should expose a single, consistent microfrontend integration approach: **Qiankun registration + lifecycle**.
- MFEs must be prepared to run with **sandbox + style isolation** constraints.
- We keep the option to revisit Module Federation later if we converge on a single framework/versioning strategy and want dependency sharing for performance.

