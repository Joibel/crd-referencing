# Local `$ref` in CRD schemas: what would it save?

Kubernetes requires a CustomResourceDefinition's schema to be fully inlined.
Every use of a type repeats its whole schema, so CRDs that embed types such as
`PodSpec` or `Container` several times get very large.

This repository measures what would change if a CRD could define a type once and
refer to it with `$ref`. It contains:

- a prototype of [controller-gen](https://github.com/kubernetes-sigs/controller-tools) that emits local references
- 267 CRDs from 25 projects, generated with and without references
- the scripts to reproduce and check the numbers

This is an experiment. No released Kubernetes accepts these CRDs, because the API
server rejects `$ref` and `definitions` in CRD schemas. I used the projects
listed here as test data, and they have not endorsed this work.

## Results

Across all 267 CRDs, the stored (protobuf) size falls from 43.0 MB to
16.5 MB, a saving of 62%. 185 CRDs get smaller, 82 do not change, and none grow.

Some projects trim their CRDs after running controller-gen, so their "before"
figure is larger than what they ship. For the 162 CRDs whose generated schema is
identical to the one the project commits, the saving is 48%.

Sizes are in KB (1,000 bytes) of protobuf.

| Project | CRDs | Before | After | Saved | Largest saving |
|---|--:|--:|--:|--:|---|
| argo-cd | 3 | 1,478 | 118 | 92% | `applicationsets` 1,252 → 62 |
| argo-workflows | 8 | 10,137 | 1,319 | 87% | `workflows` 4,245 → 273 |
| kserve | 12 | 3,088 | 513 | 83% | `llminferenceservices` 1,030 → 156 |
| kuberay | 4 | 1,536 | 384 | 75% | `rayjobs` 522 → 110 |
| victoriametrics-operator | 27 | 2,750 | 1,042 | 62% | `vmclusters` 308 → 69 |
| spark-operator | 3 | 922 | 356 | 61% | `scheduledsparkapplications` 443 → 161 |
| actions-runner-controller | 9 | 3,011 | 1,333 | 56% | `autoscalingrunnersets` 623 → 172 |
| prometheus-operator | 10 | 2,829 | 1,268 | 55% | `alertmanagerconfigs` 703 → 146 |
| cloud-on-k8s | 12 | 6,104 | 2,777 | 55% | `agents` 984 → 218 |
| opentelemetry-operator | 5 | 388 | 195 | 50% | `opentelemetrycollectors` 208 → 104 |
| rook | 19 | 935 | 488 | 48% | `cephclusters` 262 → 93 |
| cert-manager | 6 | 457 | 252 | 45% | `clusterissuers` 144 → 75 |
| argo-rollouts | 5 | 1,643 | 943 | 43% | `rollouts` 355 → 206 |
| argo-events | 3 | 217 | 127 | 41% | `eventsources` 96 → 63 |
| jobset | 1 | 380 | 226 | 41% | `jobsets` 380 → 226 |
| keda | 7 | 373 | 225 | 40% | `scaledjobs` 315 → 178 |
| tekton-pipeline | 8 | 908 | 596 | 34% | `tasks` 260 → 123 |
| external-secrets | 25 | 711 | 473 | 34% | `clustersecretstores` 224 → 129 |
| kueue | 17 | 483 | 322 | 33% | `workloads` 347 → 203 |
| cloudnative-pg | 11 | 709 | 479 | 32% | `poolers` 343 → 198 |
| crossplane | 16 | 500 | 351 | 30% | `deploymentruntimeconfigs` 317 → 172 |
| kubevirt | 18 | 1,200 | 899 | 25% | `kubevirts` 160 → 61 |
| gateway-api | 10 | 881 | 696 | 21% | `httproutes` 300 → 191 |
| cluster-api | 17 | 1,315 | 1,056 | 20% | `clusterclasses` 202 → 141 |
| velero | 11 | 93 | 85 | 9% | `schedules` 18 → 15 |

- [CRDS.md](CRDS.md) lists every CRD.
- [results.csv](results.csv) has YAML, JSON and protobuf sizes, schema node counts and reference counts.
- [baseline-check.csv](baseline-check.csv) compares each baseline with the CRD committed in the project's repository.

Some projects strip descriptions with `maxDescLen=0`. The `with-descriptions`
rows in `results.csv` show what their sizes would be with descriptions kept.

## How a reference works

```yaml
openAPIV3Schema:
  properties:
    spec:
      properties:
        main:
          description: The main container.
          $ref: '#/definitions/io.k8s.api.core.v1.Container'
  definitions:
    io.k8s.api.core.v1.Container:
      type: object
      properties: ...
```

- A reference can only point to `definitions` at the root of the same version's schema. There are no references to other CRDs, files or URLs.
- Fields beside a `$ref` replace the same field of the definition. Fields that give a schema its structure (`type`, `properties`, `items`, `allOf` and similar) are not allowed there. About 99% of the references generated here have nothing beside them, or only a `description`.
- Reference cycles are an error.

[RULES.md](RULES.md) has the full rules, including what the API server would do and
what is not decided yet.

The generator only emits a reference if expanding it gives back exactly the
schema that controller-gen produces today. It leaves a type inline unless moving
it into `definitions` makes the CRD smaller. `cmd/crdsize` has its own expander
and checks that every CRD expands to the original. The result is in the
`lossless` column of `results.csv`.

## Limits of these measurements

- I measured the size of the CRD object, not API server memory. An API server that expands references when it loads a CRD would hold the same schema in memory as it does now.
- The sizes are for controller-gen's output, before any changes a project makes afterwards.
- I ran every project with this version of controller-gen, not the version it pins.
- I haven't compared KubeVirt's baselines with what it ships, because it builds its CRDs at run time.
- References only remove repetition inside one CRD. If several CRDs each use a type once, every one of them still has its own copy.

## Reproducing

You need Go, git and bash.

```bash
./fetch.sh /tmp/src velero          # leave out the project names to fetch everything
./run.sh /tmp/src /tmp/out velero   # prints the same columns as results.csv
```

Expect each CRD to be about 36 bytes smaller than in `results.csv`, with or
without references. controller-gen records its own version in an annotation, and
my build had a longer version string.

To use the prototype on your own project:

```bash
(cd controller-tools && go build -o /tmp/controller-gen ./cmd/controller-gen)
/tmp/controller-gen crd:localRefs=true paths=./api/... output:dir=/tmp/crds
```

## Layout

| Path | Contents |
|---|---|
| `RULES.md` | How `$ref` would work in a CRD schema |
| `controller-tools/` | controller-tools at upstream commit `db957d134f7f`, plus the prototype. The change is in `pkg/crd/localrefs.go` and `pkg/crd/gen.go`. |
| `crds/<project>/base`, `refs` | CRDs generated with the project's own options, without and with references |
| `crds/<project>/base-docs`, `refs-docs` | The same with descriptions kept, for projects that strip them |
| `projects.tsv` | The projects, releases and options tested |
| `cmd/crdsize` | Measures sizes and checks that references expand to the original |
| `cmd/shipped` | Compares baselines with committed CRDs |
| `cmd/overrides` | Counts the fields used beside `$ref` |

## Licences

The code here is under the [Apache License 2.0](LICENSE), as is controller-tools.

The files in `crds/` are generated from the source of the projects in
`projects.tsv`, and stay under those projects' licences. `crds/cloud-on-k8s` is
under the [Elastic License 2.0](crds/cloud-on-k8s/LICENSE.txt), and the rest are
under Apache 2.0. In each `refs` directory, the prototype has replaced repeated
schemas with references.
