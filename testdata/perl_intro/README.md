# Perl_intro sample corpus

Selected sample scripts from [learnbyexample/Perl_intro](https://github.com/learnbyexample/Perl_intro) (`perl_programs/`), adapted as `perlcompat` test cases for comparing **system Perl** and **miniperl**.

## Attribution / License

The original scripts are from *Perl introductory course* by Sundeep Agarwal:
- Repository: https://github.com/learnbyexample/Perl_intro
- License: [CC BY-NC-SA 4.0](https://creativecommons.org/licenses/by-nc-sa/4.0/)

Some tests were minimally adjusted for deterministic cross-implementation comparison (e.g. sorting hash keys/values for display, fixing random choices). These adaptations are for testing purposes.

## Running

Generate/refresh golden output with system Perl:

```sh
go run ./cmd/perlcompat -root testdata/perl_intro -update -v
```

Compare system Perl golden with miniperl:

```sh
go run ./cmd/perlcompat -root testdata/perl_intro -miniperl ./bin/miniperl -v -keep-going
```

Run a subset:

```sh
go run ./cmd/perlcompat -root testdata/perl_intro -miniperl ./bin/miniperl -run 'regex|arrays' -v
```

## Notes

- `stdin.txt` is supported by `cmd/perlcompat` as test input.
- Some scripts from the upstream repository are not included yet because they require interactive input, external commands, file fixtures, or non-deterministic behavior.
