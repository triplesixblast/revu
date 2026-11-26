# revu

Review git diffs in your terminal the way you review pull requests on GitHub.

> Work in progress.

## Install

```sh
go install github.com/triplesixblast/revu@latest
```

## Usage

```sh
revu                 # working tree changes
revu HEAD~3          # a single commit
revu main..feature   # a range
```
