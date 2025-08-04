# Deadcode

### Install package

```bash
go install golang.org/x/tools/cmd/deadcode@latest
```

### Running

```bash
deadcode ./cmd/.
```

### Output

```bash
cmd/main.go:11:6: unreachable func: unreachable
cmd/main.go:19:6: unreachable func: Public
```
