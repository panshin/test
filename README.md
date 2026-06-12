# linecount

Simple CLI utility for counting lines in a text file.

## Usage

```sh
go build -o linecount .
./linecount file.txt
```

## Exit codes

- `0` - success
- `1` - read or IO error
- `2` - invalid usage
