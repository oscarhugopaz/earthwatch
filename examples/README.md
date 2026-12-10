# Examples

Three watches to try with the v0 runner:

```console
$ go build -o bin/earthwatch ./cmd/earthwatch
$ ./bin/earthwatch apply -f examples/vineyard.yaml
$ ./bin/earthwatch apply -f examples/rotterdam-flood.yaml
$ ./bin/earthwatch apply -f examples/santiago-heat.yaml
```

`vineyard` uses Sentinel-2 NDVI and NDMI at 20 m. `rotterdam-flood` uses the
MNDWI flood observation. `santiago-heat` uses Sentinel-3 land surface
temperature at 1 km.

The runner needs `earth` in your `PATH` and the Copernicus credentials that
`earth-cli` already uses.
