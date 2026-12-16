# Go ECS Benchmarks

Comparative benchmarks for Go Entity Component System (ECS) implementations.

> Disclaimer: This repository is maintained by the author of [Ark](https://github.com/mlange-42/ark).

## Benchmark candidates

| ECS | Tested | Latest | Activity |
|-----|--------|--------|----------|
| [Ark](https://github.com/mlange-42/ark) | v0.8.4 | ![GitHub Tag](https://img.shields.io/github/v/tag/mlange-42/ark?color=blue) ![GitHub Release Date](https://img.shields.io/github/release-date/mlange-42/ark?label=date) | ![Last commit](https://img.shields.io/github/last-commit/mlange-42/ark) |
| [Donburi](https://github.com/yohamta0/donburi-ecs) | v1.15.8 | ![GitHub Tag](https://img.shields.io/github/v/tag/yohamta0/donburi-ecs?color=blue) ![GitHub Release Date](https://img.shields.io/github/release-date/yohamta0/donburi-ecs?label=date) | ![Last commit](https://img.shields.io/github/last-commit/yohamta0/donburi-ecs) |
| [go‑gameengine‑ecs](https://github.com/marioolofo/go-gameengine-ecs) | v0.9.0 | ![GitHub Tag](https://img.shields.io/github/v/tag/marioolofo/go-gameengine-ecs?color=blue) ![GitHub Release Date](https://img.shields.io/github/release-date/marioolofo/go-gameengine-ecs?label=date) | ![Last commit](https://img.shields.io/github/last-commit/marioolofo/go-gameengine-ecs) |
| [GOKe](https://github.com/kjkrol/goke) | v3.10.0 | ![GitHub Tag](https://img.shields.io/github/v/tag/kjkrol/goke?color=blue) ![GitHub Release Date](https://img.shields.io/github/release-date/kjkrol/goke?label=date) | ![Last commit](https://img.shields.io/github/last-commit/kjkrol/goke) |
| [unitoftime/ecs](https://github.com/unitoftime/ecs) | v0.0.3 | ![GitHub Tag](https://img.shields.io/github/v/tag/unitoftime/ecs?color=blue) ![GitHub Release Date](https://img.shields.io/github/release-date/unitoftime/ecs?label=date) | ![Last commit](https://img.shields.io/github/last-commit/unitoftime/ecs) |
| [Volt](https://github.com/akmonengine/volt) | v1.9.0 | ![GitHub Tag](https://img.shields.io/github/v/tag/akmonengine/volt?color=blue) ![GitHub Release Date](https://img.shields.io/github/release-date/akmonengine/volt?label=date) | ![Last commit](https://img.shields.io/github/last-commit/akmonengine/volt) |

Candidates are always displayed in alphabetical order.

In case you develop or use a Go ECS that is not in the list and that want to see here,
please open an issue or make a pull request.
See the section on [Contributing](#contributing) for details.

In case you are a developer or user of an implementation included here,
feel free to check the benchmarked code for any possible improvements.
Open an issue if you want a version update.

## Features

| ECS | Type-safe API | ID-based API | Relations | Events<sup>[1]</sup> | Batches<sup>[2]</sup> | Command buffer |
|-----|:-------------:|:------------:|:---------:|:-------:|:-------:|:--------------:|
| [Ark](https://github.com/mlange-42/ark) | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ |
| [Donburi](https://github.com/yohamta0/donburi-ecs) | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ |
| [go‑gameengine‑ecs](https://github.com/marioolofo/go-gameengine-ecs) | ❌ | ✅ | ❌ | ❌ | ❌ | ❌ |
| [GOKe](https://github.com/kjkrol/goke) | ✅ |  ✅ | ❌ | ❌ |  ✅ | ✅ |
| [unitoftime/ecs](https://github.com/unitoftime/ecs) | ✅ | ❌ | ❌ | ❌ | ❌ | ✅ |
| [Volt](https://github.com/akmonengine/volt) | ✅ | ❌ | ❌ | ✅ | ❌ | ❌ |

[1] ECS lifecycle events, allowing to react to entity creation, component addition, ...  
[2] Faster batch operations for entity creation etc.

## Benchmarks

Last run: Wed, 16 Dec 2026 19:59:07 UTC  
CPU: Intel(R) Xeon(R) 6975P-C


For each benchmark, the left plot panel and the table show the time spent per entity,
while the right panel shows the total time.

Note that the Y axis has logarithmic scale in all plots.
So doubled bar or line height is not doubled time!

All components used in the benchmarks have two `float64` fields.
Where components are created or added, every candidate writes the same non-zero values into them,
as part of the measured time.
The initial capacity of the world is set to 1024 where this is supported.

### Query

`N` entities with components `Position` and `Velocity`.
10x `N` entities with components `Position`.

- Query all `[Position, Velocity]` entities, and add the velocity vector to the position vector.

![query2comp](docs/results/query2comp.svg)

| N | Ark | Ark (tables) | Donburi | ggecs | GOKe | uot | Volt |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | 58.85ns | 63.09ns | 67.73ns | 46.30ns | 19.95ns | 13.02ns | 15.24ns |
| 4 | 18.99ns | 16.09ns | 33.65ns | 14.02ns | 5.71ns | 5.47ns | 4.66ns |
| 16 | 5.43ns | 4.38ns | 24.83ns | 6.33ns | 1.85ns | 3.20ns | 2.17ns |
| 64 | 2.51ns | 1.61ns | 22.77ns | 4.83ns | 0.92ns | 2.81ns | 1.57ns |
| 256 | 1.61ns | 0.94ns | 22.42ns | 4.15ns | 0.73ns | 2.59ns | 1.56ns |
| 1k | 1.38ns | 0.76ns | 22.34ns | 4.15ns | 0.68ns | 2.51ns | 1.47ns |
| 16k | 1.46ns | 0.93ns | 26.26ns | 4.01ns | 0.91ns | 2.50ns | 1.49ns |
| 256k | 1.56ns | 1.11ns | 22.73ns | 3.91ns | 1.14ns | 2.53ns | 1.53ns |
| 1M | 1.59ns | 1.12ns | 29.51ns | 3.85ns | 1.17ns | 2.55ns | 1.54ns |


> **Note:** Donburi, unitoftime/ecs, and Volt use a callback-based approach for their query loops.
As a result, iteration speed may degrade if the callback contains complex logic
and the Go compiler is unable to inline it.

### Query fragmented, inner

Query where the matching entities are fragmented over 32 archetypes.

`N` entities with components `Position` and `Velocity`.
Each of these `N` entities has some combination of components
`C1`, `C2`, ..., `C5`, so entities are fragmented over up to 32 archetypes.

- Query all `[Position, Velocity]` entities, and add the velocity vector to the position vector.

![query32arch](docs/results/query32arch.svg)

| N | Ark | Ark (tables) | Donburi | GOKe | ggecs | uot | Volt |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | 55.95ns | 59.70ns | 67.94ns | 19.52ns | 47.14ns | 13.07ns | 15.48ns |
| 4 | 22.33ns | 28.22ns | 45.09ns | 16.49ns | 15.87ns | 11.51ns | 7.28ns |
| 16 | 16.81ns | 22.54ns | 39.84ns | 14.81ns | 10.34ns | 16.58ns | 5.68ns |
| 64 | 9.27ns | 11.30ns | 30.19ns | 7.69ns | 7.20ns | 10.03ns | 3.56ns |
| 256 | 4.71ns | 4.28ns | 24.89ns | 3.03ns | 4.91ns | 4.79ns | 1.96ns |
| 1k | 2.68ns | 1.68ns | 22.85ns | 1.42ns | 4.26ns | 3.08ns | 1.55ns |
| 16k | 1.44ns | 0.97ns | 26.40ns | 0.95ns | 3.89ns | 2.57ns | 1.45ns |
| 256k | 1.56ns | 1.12ns | 31.38ns | 1.27ns | 3.75ns | 2.54ns | 1.48ns |
| 1M | 1.56ns | 1.12ns | 67.71ns | 1.27ns | 3.54ns | 2.50ns | 1.45ns |


> **Note:** Donburi, unitoftime/ecs, and Volt use a callback-based approach for their query loops.
As a result, iteration speed may degrade if the callback contains complex logic
and the Go compiler is unable to inline it.

### Query fragmented, outer

Query where there are 256 non-matching archetypes.

`N` entities with components `Position` and `Velocity`.
Another `4 * N` entities with `Position` and some combination of 8 components
`C1`, ..., `C8`, so these entities are fragmented over up to 256 archetypes.

- Query all `[Position, Velocity]` entities, and add the velocity vector to the position vector.

![query256arch](docs/results/query256arch.svg)

| N | Ark | Ark (tables) | Donburi | ggecs | GOKe | uot | Volt |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | 60.35ns | 61.75ns | 68.34ns | 55.28ns | 19.61ns | 12.78ns | 14.86ns |
| 4 | 19.01ns | 15.81ns | 33.30ns | 22.18ns | 5.55ns | 7.14ns | 4.42ns |
| 16 | 5.43ns | 4.31ns | 25.03ns | 14.32ns | 1.85ns | 3.78ns | 2.03ns |
| 64 | 2.41ns | 1.60ns | 22.26ns | 14.21ns | 0.91ns | 2.92ns | 1.60ns |
| 256 | 1.56ns | 0.95ns | 22.11ns | 6.35ns | 0.72ns | 2.61ns | 1.54ns |
| 1k | 1.30ns | 0.75ns | 21.87ns | 4.66ns | 0.67ns | 2.55ns | 1.49ns |
| 16k | 1.43ns | 0.92ns | 22.34ns | 3.66ns | 0.90ns | 2.45ns | 1.48ns |
| 256k | 1.57ns | 1.09ns | 22.88ns | 3.69ns | 1.14ns | 2.49ns | 1.51ns |
| 1M | 1.62ns | 1.10ns | 23.66ns | 3.71ns | 1.14ns | 2.50ns | 1.49ns |


> **Note:** Donburi, unitoftime/ecs, and Volt use a callback-based approach for their query loops.
As a result, iteration speed may degrade if the callback contains complex logic
and the Go compiler is unable to inline it.

### Component random access

`N` entities with component `Position`.
All entities are collected into a slice, and the slice is shuffled.

* Iterate the shuffled entities.
* For each entity, get its `Position` and sum up their `X` fields.

![random](docs/results/random.svg)

| N | Ark | Donburi | GOKe | ggecs | uot | Volt |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | 1.36ns | 4.79ns | 1.93ns | 5.16ns | 23.87ns | 4.50ns |
| 4 | 1.35ns | 4.64ns | 1.79ns | 5.51ns | 23.63ns | 4.45ns |
| 16 | 1.36ns | 5.11ns | 1.87ns | 7.96ns | 23.74ns | 4.40ns |
| 64 | 1.34ns | 4.77ns | 1.88ns | 8.34ns | 26.85ns | 4.51ns |
| 256 | 1.38ns | 4.75ns | 1.80ns | 8.11ns | 27.69ns | 4.44ns |
| 1k | 1.35ns | 5.48ns | 1.88ns | 9.69ns | 27.47ns | 4.37ns |
| 16k | 1.80ns | 10.59ns | 2.30ns | 12.27ns | 32.96ns | 4.99ns |
| 256k | 3.44ns | 49.90ns | 4.03ns | 33.27ns | 132.21ns | 8.79ns |
| 1M | 25.40ns | 148.57ns | 34.24ns | 125.12ns | 299.13ns | 66.28ns |


### Create entities

- Create `N` entities with components `Position` and `Velocity`, and set their values.

The operation is performed once before benchmarking,
to exclude memory allocation, archetype creation etc.
See the benchmark below for entity creation with allocation.

![create2comp](docs/results/create2comp.svg)

| N | Ark | Ark (batch) | Donburi | ggecs | GOKe | uot | Volt |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | 475.65ns | 505.51ns | 1.42us | 629.01ns | 447.59ns | 670.00ns | 715.30ns |
| 4 | 171.43ns | 135.91ns | 510.58ns | 268.20ns | 125.31ns | 258.59ns | 249.68ns |
| 16 | 72.29ns | 49.84ns | 299.36ns | 221.95ns | 42.09ns | 157.47ns | 127.31ns |
| 64 | 44.30ns | 22.57ns | 271.74ns | 159.04ns | 13.71ns | 141.73ns | 85.01ns |
| 256 | 40.41ns | 16.77ns | 208.16ns | 144.32ns | 7.40ns | 94.16ns | 64.35ns |
| 1k | 31.62ns | 15.70ns | 197.47ns | 155.89ns | 5.71ns | 269.78ns | 54.86ns |
| 16k | 28.09ns | 13.52ns | 209.30ns | 165.59ns | 8.14ns | 281.33ns | 51.05ns |
| 256k | 28.15ns | 13.41ns | 211.09ns | 168.47ns | 9.90ns | 329.10ns | 51.12ns |
| 1M | 29.13ns | 13.73ns | 189.38ns | 244.78ns | 9.61ns | 454.04ns | 50.24ns |


### Create entities, allocating

- Create `N` entities with components `Position` and `Velocity`, and set their values.

Each round is performed on a fresh world.
This reflects the creation of the first entities with a certain components set in your game or application.
As soon as things stabilize, the benchmarks for entity creation without allocation (above) apply.

Low `N` values might be biased by things like archetype creation and memory allocation,
which is handled differently by different implementations.

![create2comp_alloc](docs/results/create2comp_alloc.svg)

| N | Ark | Ark (batch) | Donburi | GOKe | ggecs | uot | Volt |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | 15.64us | 15.89us | 7.47us | 5.78us | 18.27us | 3.74us | 3.71us |
| 4 | 4.18us | 4.10us | 2.34us | 1.39us | 5.54us | 1.29us | 1.25us |
| 16 | 1.07us | 1.11us | 1.14us | 412.21ns | 1.73us | 568.46ns | 442.88ns |
| 64 | 301.49ns | 279.95ns | 497.29ns | 121.36ns | 661.18ns | 360.23ns | 197.37ns |
| 256 | 109.91ns | 90.06ns | 381.17ns | 48.35ns | 398.69ns | 252.94ns | 141.71ns |
| 1k | 68.69ns | 46.70ns | 334.93ns | 43.84ns | 295.59ns | 277.41ns | 141.36ns |
| 16k | 66.69ns | 58.79ns | 386.87ns | 17.40ns | 324.75ns | 205.78ns | 124.39ns |
| 256k | 87.31ns | 51.69ns | 508.82ns | 14.47ns | 790.93ns | 311.88ns | 152.78ns |
| 1M | 68.54ns | 36.82ns | 473.79ns | 27.99ns | 1.59us | 335.15ns | 177.19ns |


### Create large entities

- Create `N` entities with 10 components `C1`, ..., `C10`, and set their values.

The operation is performed once before benchmarking,
to exclude things like archetype creation and memory allocation.

![create10comp](docs/results/create10comp.svg)

| N | Ark | Ark (batch) | Donburi | ggecs | GOKe | uot | Volt |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | 513.38ns | 578.57ns | 2.21us | 815.57ns | 573.49ns | 990.49ns | 2.48us |
| 4 | 188.24ns | 186.62ns | 1.29us | 489.91ns | 145.59ns | 463.07ns | 1.09us |
| 16 | 86.20ns | 65.36ns | 1.11us | 485.36ns | 40.26ns | 279.44ns | 851.40ns |
| 64 | 73.71ns | 37.30ns | 877.35ns | 390.11ns | 20.53ns | 251.89ns | 576.20ns |
| 256 | 64.43ns | 35.03ns | 811.65ns | 402.79ns | 13.40ns | 217.27ns | 488.32ns |
| 1k | 55.29ns | 33.17ns | 821.10ns | 438.63ns | 27.39ns | 462.57ns | 492.75ns |
| 16k | 52.89ns | 29.10ns | 841.72ns | 441.11ns | 27.54ns | 484.57ns | 478.83ns |
| 256k | 52.69ns | 29.32ns | 810.66ns | 490.68ns | 39.79ns | 542.60ns | 480.68ns |
| 1M | 52.65ns | 30.32ns | 812.52ns | 543.11ns | 64.57ns | 652.44ns | 476.76ns |


### Add/remove component

`N` entities with component `Position`.

- Add `Velocity` to all entities, and set its value.
- Remove `Velocity` from all entities.

One iteration is performed before the benchmarking starts, to exclude memory allocation.

![add_remove](docs/results/add_remove.svg)

| N | Ark | Ark (batch) | Donburi | ggecs | GOKe | uot | Volt |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | 55.58ns | 94.63ns | 195.39ns | 230.54ns | 253.13ns | 210.22ns | 86.11ns |
| 4 | 62.25ns | 26.60ns | 212.31ns | 242.83ns | 69.57ns | 211.55ns | 89.77ns |
| 16 | 61.60ns | 10.60ns | 211.38ns | 272.98ns | 24.25ns | 215.44ns | 80.83ns |
| 64 | 60.19ns | 6.22ns | 200.79ns | 245.72ns | 10.60ns | 225.74ns | 78.78ns |
| 256 | 60.68ns | 5.52ns | 202.94ns | 249.36ns | 7.67ns | 234.75ns | 80.33ns |
| 1k | 58.92ns | 4.78ns | 202.07ns | 267.39ns | 8.14ns | 541.23ns | 84.56ns |
| 16k | 60.50ns | 5.21ns | 236.60ns | 277.15ns | 17.74ns | 592.27ns | 79.77ns |
| 256k | 61.91ns | 6.18ns | 214.76ns | 352.95ns | 21.94ns | 819.33ns | 79.46ns |
| 1M | 62.58ns | 6.59ns | 224.86ns | 622.58ns | 26.00ns | 1.23us | 78.42ns |


### Add/remove component, large entity

`N` entities with component `Position` and 10 further components `C1`, ..., `C10`.

- Add `Velocity` to all entities, and set its value.
- Remove `Velocity` from all entities.

One iteration is performed before the benchmarking starts, to exclude memory allocation.

![add_remove_large](docs/results/add_remove_large.svg)

| N | Ark | Ark (batch) | Donburi | ggecs | GOKe | uot | Volt |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | 187.47ns | 254.84ns | 573.61ns | 476.16ns | 343.78ns | 426.58ns | 236.83ns |
| 4 | 221.93ns | 66.80ns | 595.74ns | 516.75ns | 98.15ns | 448.33ns | 245.46ns |
| 16 | 208.38ns | 26.71ns | 583.39ns | 488.42ns | 35.99ns | 460.65ns | 235.23ns |
| 64 | 202.69ns | 15.60ns | 573.41ns | 511.55ns | 18.39ns | 467.28ns | 230.29ns |
| 256 | 206.91ns | 11.95ns | 553.39ns | 484.55ns | 19.26ns | 486.31ns | 233.97ns |
| 1k | 210.34ns | 9.80ns | 616.32ns | 511.99ns | 39.06ns | 893.08ns | 230.80ns |
| 16k | 211.27ns | 12.32ns | 639.18ns | 523.94ns | 49.73ns | 926.64ns | 227.96ns |
| 256k | 327.99ns | 22.74ns | 791.81ns | 833.18ns | 84.23ns | 1.48us | 262.07ns |
| 1M | 244.23ns | 24.01ns | 747.02ns | 1.14us | 111.28ns | 1.72us | 265.36ns |


### Delete entities

`N` entities with components `Position` and `Velocity`.

* Delete all entities

![delete2comp](docs/results/delete2comp.svg)

| N | Ark | Ark (batch) | Donburi | GOKe | ggecs | uot | Volt |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | 100.91ns | 160.79ns | 209.25ns | 725.85ns | 334.07ns | 118.67ns | 155.65ns |
| 4 | 45.71ns | 43.55ns | 71.16ns | 185.78ns | 134.82ns | 48.05ns | 59.35ns |
| 16 | 31.19ns | 13.49ns | 41.74ns | 52.90ns | 86.08ns | 29.86ns | 29.26ns |
| 64 | 23.62ns | 5.72ns | 35.04ns | 18.18ns | 68.46ns | 28.97ns | 21.53ns |
| 256 | 18.25ns | 3.26ns | 27.44ns | 8.96ns | 58.66ns | 26.22ns | 20.00ns |
| 1k | 16.57ns | 2.93ns | 24.34ns | 7.94ns | 62.45ns | 23.58ns | 17.71ns |
| 16k | 15.36ns | 2.60ns | 26.45ns | 8.98ns | 67.89ns | 25.90ns | 17.48ns |
| 256k | 15.54ns | 3.26ns | 26.42ns | 10.45ns | 141.56ns | 53.74ns | 18.14ns |
| 1M | 15.54ns | 3.43ns | 33.36ns | 17.89ns | 195.18ns | 73.68ns | 19.26ns |


### Delete large entities

`N` entities with 10 components `C1`, ..., `C10`.

* Delete all entities

![delete10comp](docs/results/delete10comp.svg)

| N | Ark | Ark (batch) | Donburi | ggecs | GOKe | uot | Volt |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | 141.33ns | 227.58ns | 252.49ns | 485.15ns | 766.19ns | 115.71ns | 213.52ns |
| 4 | 112.42ns | 58.50ns | 123.19ns | 212.53ns | 196.84ns | 46.71ns | 93.84ns |
| 16 | 75.19ns | 19.13ns | 90.59ns | 127.74ns | 54.95ns | 28.07ns | 70.95ns |
| 64 | 61.25ns | 8.26ns | 78.02ns | 108.96ns | 20.03ns | 30.63ns | 57.44ns |
| 256 | 53.23ns | 5.09ns | 67.73ns | 92.49ns | 13.43ns | 26.28ns | 52.12ns |
| 1k | 51.79ns | 5.60ns | 71.98ns | 98.38ns | 15.28ns | 23.14ns | 50.33ns |
| 16k | 51.93ns | 6.77ns | 72.40ns | 115.25ns | 16.76ns | 25.49ns | 51.93ns |
| 256k | 54.83ns | 7.87ns | 71.19ns | 202.48ns | 39.33ns | 51.72ns | 51.76ns |
| 1M | 52.51ns | 11.63ns | 74.19ns | 247.21ns | 53.17ns | 66.03ns | 54.63ns |


### Create world

- Create a new world

| N | Ark | Donburi | GOKe | ggecs | uot | Volt |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | 17.39us | 1.65us | 522.95us | 142.02us | 1.56us | 12.26us |


### Popularity

Given that all tested projects are on Github, we can use the star history as a proxy here.

<p align="center">
<a title="Star History Chart" href="https://star-history.com/#mlange-42/ark&yohamta0/donburi-ecs&marioolofo/go-gameengine-ecs&kjkrol/goke&unitoftime/ecs&akmonengine/volt&Date">
<img src="https://api.star-history.com/svg?repos=mlange-42/ark,yohamta0/donburi-ecs,marioolofo/go-gameengine-ecs,kjkrol/goke,unitoftime/ecs,akmonengine/volt&type=Date" alt="Star History Chart" width="600"/>
</a>
</p>

## Running the benchmarks

Run the benchmarks using the following command:

```shell
go run . -test.benchtime=10x
```

> On PowerShell use this instead:  
> `go run . --% -test.benchtime=10x`

The `benchtime` limit is required for some of the benchmarks that have a high
setup cost which is not timed. They would take forever otherwise.
The benchmarks can take up to one hour to complete.

To run a selection of benchmarks, add their names as arguments:

```shell
go run . query2comp query32arch
```

To create the plots, run `plot/plot.py`. The following packages are required:
- numpy
- pandas
- matplotlib

```
pip install -r ./plot/requirements.txt
python plot/plot.py
```

## Contributing

Developers of ECS frameworks are welcome to add their implementation to the benchmarks.
However, there are a few (quality) criteria that need to be fulfilled for inclusion:

- All benchmarks must be implemented, which means that the ECS must have the required features
- The ECS must be working properly and not exhibit serious flaws; it will undergo a basic review by maintainers
- The ECS must be sufficiently documented so that it can be used without reading the code
- There must be at least basic unit tests
- Unit tests must be run in the CI of the repository
- The ECS *must not* be tightly coupled to a particular game engine, particularly graphics stuff
- There must be tagged release versions; only tagged versions will be included here

Developers of included frameworks are encouraged to review the benchmarks,
and to fix (or point to) misuse or potential optimizations.

## Automated results PRs

Pull requests from the `bench-results-update` branch are opened automatically by the `publish` job
in `.github/workflows/benchmarks.yml`, after a benchmark run on `main` — they only refresh
`README.md` and `docs/results/**` (the plotted numbers/images), never benchmark code, and don't need
the code-review criteria above. That branch is force-pushed on every run, so there's at most one such
PR open at a time, reused rather than duplicated. Everything else (`bench/**`, `go.mod`, workflow,
docs) is normal work, reviewed as usual.
