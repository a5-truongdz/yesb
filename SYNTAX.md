# yesb Syntax
> **NOTE**: `yesb` is experimental. APIs may change.

## I. The Basic
A `yesb` build script is a normal Go program.

```go
//go:build yesb_build

package main

import "github.com/a5-truongdz/yesb"

func main() {
    yesb.GoRebuildUrself()
    yesb.NewBuilder().
        UseTargets(
            yesb.NewBuildTarget().
                UseName("hello").
                UseCommands(
                    yesb.NewBuildCmd().
                        UseExecutable("echo").
                        UseArguments("Hello", "World!"),
                ),
        ).
        Build()
}

```

> **NOTE**: Your build script **MUST** be named `build.go`.
>
> **NOTE**: `build.go` **MUST** be declared `package main`.
>
> **NOTE**: The `//go:build yesb_build` tag is **REQUIRED**. It's used to avoid conflicting ith another Go project, since `build.go` is declared `package main`.
>
> **NOTE**: Your project **MUSTN'T** use the same tag.

To use `yesb`:
- Add `yesb` to your project: `go get github.com/a5-truongdz/yesb`.
- Create a `build.go` and define build targets and dependencies. (See syntax below)
> Don't forget to use `yesb.GoRebuildUrself()` to make it auto-rebuild!
>
> Don't forget to add the build tag `//go:build yesb_build`, please!
- Bootstrap it with `go build -tags yesb_build -o build build.go`.

After that you can just call `./build` to make it auto-rebuild.

You can use another output file. It's fine (but I don't recommend).

## II. Auto-rebuild
Auto-rebuild is achieved by `yesb.GoRebuildUrself()`. It's intended to be called once at the beginning of `build.go`.

When called, it compares the modification time of `build.go` with the executable. If `build.go` is newer, it rebuilds itself and restarts it.

It's also not intended to be used with `go run build.go`, it makes no sense to try and rebuild an executable from `/tmp`. `yesb` will reject it.

## III. Commands
Commands are the actual things performed by `yesb`.

There is only one type of command: `BuildCmd`.

### `BuildCmd`
`BuildCmd` describes a build command.

The arguments are given as-is, and incremental builds are opt-in through tracking.

Example:
```go
cmd := yesb.NewBuildCmd().
    UseExecutable("g++").
    UseArguments("-std=c++20", "-Wall", "main.cpp", "-o", "program").
    Track(true).
    TrackFiles("main.cpp").
    TrackReference("program")
```

Represents `g++ -std=c++20 -Wall main.cpp -o program`, which only runs when `main.cpp` is newer than `program` (or `program` doesn't exist).

```go
cmd := yesb.NewBuildCmd().
    UseExecutable("go").
    UseArguments("vet", ".")
```

```go
mk := yesb.NewBuildCmd().
    UseExecutable("mkdir").
    UseArguments("-p", "bin").
    Track(true).
    TrackExistances("bin")
```

Without tracking, the command runs everytime.

#### a, `.UseExecutable(binary)`
Specifies the executable to run.

```go
cmd.UseExecutable("go")
```

#### b, `.UseArguments(arg...)`
Specifies the command arguments.

```go
cmd.UseArguments("vet", ".")
```

#### c, `.Track(state)`
When tracking is enabled, the command only runs if one of its tracked files is newer than the reference file.

It can be enabled or disabled.

```go
cmd.Track(true)
```

#### d, `.TrackFiles(files...)`
Specifies files to track.

Multiple files are allowed.

```go
cmd.TrackFiles("hello.c", "foo.c")
```

#### e, `.TrackReference(file)`
Specifies the reference to compare with track files.

```go
cmd.TrackReference("hello")
```

#### f, `.TrackExistances()`
Specifies files or directories to track for existance.

Multiple ones are allowed.

```go
cmd.TrackExistances("foo", "bar")
```

## IV. Build Targets
A build target groups commands together.

Example:
```go
all := yesb.NewBuildTarget().
    UseName("all").
    UseCommands(hello).
    DependsOn(clean)
```

### 1. `.UseName(name)`
Since `yesb` (and Go itself) have no idea what the variable name you assiged the build target to, it's required for you to manually specify the target name.

It is recommended to set this the same as your variable name to avoid confusion.

```go
target.UseName("target")
```

### 2. `.UseCommands(cmd...)`
Adds commands to the target.

Multiple commands are allowed.

```go
target.UseCommands(compile, link, run)
```

### 3. `.DependsOn(target...)`
Adds dependencies to the target.

Multiple dependencies are allowed.

```go
target.DependsOn(hello)
```

## V. Builder
A builder is responsible for traversing and executing the build graph.

Example:
```go
builder := yesb.NewBuilder().
    UseTargets(clean, all).
    Build()
```

### 1. `.UseTargets(target...)`
Adds targets to the build graph.

Multiple targets are allowed.

```go
builder.UseTargets(program)
```

### 2. `.Build()`
Traverses the build graph usng DFS and executes the required commands.

Dependency cycle are also detected. If a cycle is detected, it will reports the cycle and exits without recursively traversing forever.

It also checks whether each command is up-to-date, and skip them to save time.

It is intended to only called once at the end of `build.go`, or called last on a chained expression (since it returns nothing).