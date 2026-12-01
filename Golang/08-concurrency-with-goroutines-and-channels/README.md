# Golang Tutorial 8: Concurrency with goroutines and channels

Code for the fenixara.com tutorial: https://fenixara.com/golang-tutorial-8-concurrency-in-golang/

# Golang Tutorial 8: Concurrency (runnable code)

Go 1.27.3. One module, one `main` package per folder. Run from this folder:

```bash
go run ./goroutines   # main exits before the goroutine finishes
go run ./channels     # unbuffered and buffered channels, close and range
go run ./waitgroup    # wg.Add/Done/Wait and wg.Go (Go 1.25+)
go run ./race         # unsafe counter, a different wrong number each run
go run -race ./race 2>&1 | grep -E "WARNING|main.go|expected|Found|exit status"
go run ./mutex        # the same counter with sync.Mutex: always 10000
go run ./workerpool   # 3 workers, 9 jobs of 100ms each: about 300ms
go run ./pipeline     # generate -> square -> square
go run ./deadlock     # fails on purpose: all goroutines are asleep
```

Checks: `gofmt -l .` and `go vet ./...` are clean. Outputs of goroutines, race and workerpool change from run to run.
