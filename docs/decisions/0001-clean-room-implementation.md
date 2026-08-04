# ADR-0001: Build a clean-room implementation

- **Status:** Accepted
- **Date:** 2026-08-04

## Context

The project began from a desire to practice the learning objectives described in an Apache-licensed DevOps course-notes repository. Copying its notes or lightly renaming its Terraform would create little engineering value and would make authorship unclear.

## Decision

Implement the application, infrastructure modules, Kubernetes resources, automation, and documentation from a blank repository. Reference the source of learning inspiration in the README and NOTICE, but do not include its files or claim its course material as original work.

## Consequences

The repository can be discussed as an independently implemented portfolio project while remaining transparent about its inspiration. The maintainer must still deploy, operate, troubleshoot, and understand the platform before claiming hands-on production-equivalent experience.

