# pilot-geo

The geometry of [Fareline](https://github.com/tycheg/pilot-model), the ReasonR pilot: a module with two native modules (RFC §15.7, compiler plan 0030). Their declarations are in ReasonR, their bodies in Go.

```rr
## The rider hears the car is about a kilometer away
if Earth.distanceKm(lat1: atLat, lon1: atLon, lat2: pickupLat, lon2: pickupLon) <= 1.0
  approaching()

## The units within two grid steps of the pickup
let here = H3.cell(lat: pickupLat, lon: pickupLon, res: 9)
return [Unit].where(at in H3.ring(origin: here, k: 2)).limit(100).select(id)
```

## Earth

Distances and bearings on a spherical Earth of radius 6371.0088 km (`src/contexts/Earth/earth.rr`). It is not called Geo: the pilot has a bounded context Geo, its cities and regions.

| Function | Result |
|---|---|
| `distanceKm(lat1, lon1, lat2, lon2)` | The great-circle distance in kilometers |
| `bearing(lat1, lon1, lat2, lon2)` | The initial bearing, 0 to 360 degrees from north |

## H3

The hexagonal grid of [Uber's H3](https://h3geo.org) over [h3-go](https://github.com/uber/h3-go), which wraps the C library with cgo (`src/contexts/H3/h3.rr`).

| Function | Result |
|---|---|
| `cell(lat, lon, res)` | The cell of a point at a resolution, 0 to 15 |
| `ring(origin, k)` | The cells within k steps, at most k = 50 |
| `parent(child, res)` | The ancestor at a coarser resolution |
| `children(parent, res)` | The descendants at a finer resolution, at most 2401 |
| `cells(lats, lons, res)` | The cells whose centers lie in a polygon, at most 10000 |
| `lat(center)`, `lon(center)` | The cell's center |
| `resolution(of)` | The cell's resolution |
| `distance(from, to)` | The grid steps between two cells |

`H3.Cell` is the cell's index in hexadecimal, such as `8928308280fffff`. The API accepts only valid cells.

## Use

The model requires the module in `reasonr.yaml`:

```yaml
requires:
  github.com/tycheg/pilot-geo: v0.7.3
```

The engine binary links the package `github.com/tycheg/pilot-geo/native`; the standard `reasonrd` does not:

- the platform image of [pilot-platform](https://github.com/tycheg/pilot-platform) lists it among the plugins of its manifest;
- or `reasonr-build -f plugin.yaml --host reasonrd -o pilot-geo.so` builds it as a binary plugin for an official `reasonrd` (compiler plan 0024), which `reasonrd --plugin pilot-geo.so` or `plugins:` of `engine.yaml` loads.

`reasonrd` refuses to start a model whose native functions are not linked. The build needs cgo and a C compiler.

## Development

`make check` runs the package's tests (H3's reference values, known distances and bearings) and the test project `testdata/nearby` on `reasonrd` with the package linked.
