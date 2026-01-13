# Benchmarking dynamic initializers in Go

Setup
```sh
# Generate test cases
$ go run gen/main.go
# Build stdlib
$ GODEBUG=installgoroot=all go install -pkgdir /tmp/std std
```

Testcases
1. N variables with dynamic initializers
1. N variables with static initializers
1. N functions (with same code as dynamic initializers)
1. Optimized code with N variables and N initializers moved into N/1000 `init` functions 

Benchmark
```
$ time go tool compile -I /tmp/std out/<file>.go
```

Results

| Test Case | File | Total Time |
|-----------|------|------------|
| Dynamic initializers | out/variables.go | 61.79s |
| Static initializers | out/static-variables.go | 5.103s |
| Functions | out/functions.go | 22.409s |
| Optimized | out/opt-variables.go | 14.673s |


