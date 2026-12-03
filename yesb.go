package yesb

import (
    "os"
    "os/exec"
    "fmt"
    "syscall"
    "strings"
    "time"
    "errors"
)

// enums for DFS
type dfsState int
const (
    dfsUnvisited dfsState = iota
    dfsVisiting
    dfsDone
)

// modified helper
// compare if file is newer than ref, which assumes modified
func isModified(file string, ref string) (bool, error) {
    fileInfo, err := os.Stat(file)
    if err != nil {
        return false, err
    }

    refInfo, err := os.Stat(ref)
    if err != nil {
        return false, err
    }

    return fileInfo.ModTime().After(refInfo.ModTime()), nil
}

// command helper
func constructCmd(executable string, args ...string) *exec.Cmd {
    cmd := exec.Command(executable, args...)

    cmd.Stdout = os.Stdout
    cmd.Stdin  = os.Stdin
    cmd.Stderr = os.Stderr

    return cmd
}

// warns when tracking options are set but tracking is disabled.
func warnUntracked(files []string, reference string, exists []string) {
    if len(files) != 0 {
        logWarn("tracking not set but files are specified")
    } else if reference != "" {
        logWarn("tracking not set but reference is specified")
    } else if len(exists) != 0 {
        logWarn("tracking not set but existance are specified")
    }
}

// reports whether a command must run, given its tracking options.
// it runs if any path in exists is missing, the reference is missing,
// or any file in files is newer than the reference.
func trackedModified(files []string, reference string, exists []string) (bool, error) {
    // case 1: every path in exists must exist
    for _, path := range exists {
        _, err := os.Stat(path)
        if errors.Is(err, os.ErrNotExist) {
            return true, nil
        } else if err != nil {
            return false, err
        }
    }

    // case 2: files are compared against a reference
    if len(files) > 0 {
        if reference == "" {
            logWarn("reference not specified for tracked files")
            logWarn("running anyways...")
            return true, nil
        }

        if _, err := os.Stat(reference); errors.Is(err, os.ErrNotExist) {
            return true, nil
        } else if err != nil {
            return false, err
        }

        for _, file := range files {
            modified, err := isModified(file, reference)
            if err != nil {
                return false, err
            }

            if modified {
                return true, nil
            }
        }
    }

    return false, nil
}

// log helpers
func beautify(color int, tag, format string, args ...any) {
    msg := fmt.Sprintf(format, args...)
    fmt.Printf("\033[%d;1m[%s]\033[0;1m: %s\n\033[0m", color, tag, msg)
}

func logFatal(format string, args ...any) {
    beautify(31, "error", format, args...)
}

func logInfo(format string, args ...any) {
    beautify(36, "info", format, args...)
}

func logExecute(format string, args ...any) {
    beautify(32, "execute", format, args...)
}

func logSkip(format string, args ...any) {
    beautify(34, "skip", format, args...)
}

func logTime(format string, args ...any) {
    beautify(35, "time", format, args...)
}

func logWarn(format string, args ...any) {
    beautify(33, "warn", format, args...)
}

// GoRebuildUrself rebuilds build.go when modified
// stolen from Tsoding's nob.h  aka. "Go Rebuild Urself"
// https://github.com/tsoding/nob.h
func GoRebuildUrself() {
    exe, err := os.Executable()
    if err != nil || strings.HasPrefix(exe, "/tmp") {    // ignoring /tmp/* cuz why not
        logFatal("executable not found")
        logFatal("maybe you should `go build` instead of `go run`.")
        os.Exit(69)
    }

    file := "build.go"
    modified, err := isModified(file, exe)
    if err != nil {
        logFatal("failed to stat `%s`: `%s`", file, err)
        logFatal("make sure you name your file correctly.")
        os.Exit(69)
    }

    if modified {
        logInfo("%s is modified", file)
        logInfo("rebuilding it...")

        cmd := constructCmd(
            "go", "build",
            "-tags", "yesb_build",
            "-o", exe,
            "build.go",
        )

        if err := cmd.Run(); err != nil {
            logFatal("failed to rebuild: `%s`.", err)
            logFatal("make sure yesb.go exists.")
            os.Exit(69)
        }

        if err := syscall.Exec(exe, os.Args, os.Environ()); err != nil {
            logFatal("failed to restart: `%s`.", err)
            os.Exit(69)
        }
    }
}


type cmd interface {
    construct() *exec.Cmd
    run() error
    modified() (bool, error)
}

// BuildCmd is the normal way to describe a build command.
// It is structured as "<executable> <flags> <inputs> <output flag> <output>".
// Example:
//
//     cmd := yesb.NewBuildCmd().
//         UseExecutable("g++").
//         UseFlags("-std=c++20", "-Wall").
//         WillUse("main.cpp").
//         OutputFlag("-o").
//         WillOutput("program")
//
// Represents "g++ -std=c++20 -Wall main.cpp -o program".
type BuildCmd struct {
    executable string
    uses       []string
    output     string
    outputFlag string
    flags      []string
    alwaysRun  bool
    track      bool
    files      []string
    reference  string
    exists     []string
}

// NewBuildCmd makes a new BuildCmd
func NewBuildCmd() *BuildCmd {
    return &BuildCmd{}
}

// UseExecutable specifies the executable to run.
func (c *BuildCmd) UseExecutable(binary string) *BuildCmd {
    c.executable = binary
    return c
}

// WillUse specifies files used by the command.
// Multiple files are allowed.
func (c *BuildCmd) WillUse(files ...string) *BuildCmd {
    c.uses = append(c.uses, files...)
    return c
}

// WillOutput specifies the output produced by the command.
// The output is used together with WillUse for incremental builds.
func (c *BuildCmd) WillOutput(file string) *BuildCmd {
    c.output = file
    return c
}

// OutputFlag specifies the flag placed before the output.
// It can be changed depending on what the executable expects.
func (c *BuildCmd) OutputFlag(flag string) *BuildCmd {
    c.outputFlag = flag
    return c
}

// UseFlags add flags to the command.
// Multiple flags are allowed.
func (c *BuildCmd) UseFlags(flags ...string) *BuildCmd {
    c.flags = append(c.flags, flags...)
    return c
}

// AlwaysRun forces the command to run everytime, regardless of modification time.
// It can be enabled or disabled.
func (c *BuildCmd) AlwaysRun(state bool) *BuildCmd {
    c.alwaysRun = state
    return c
}

// Track enables or disables tracking.
func (c *BuildCmd) Track(flag bool) *BuildCmd {
    c.track = flag
    return c
}

// TrackFiles specifies files to track.
// Multiple files are allowed.
func (c *BuildCmd) TrackFiles(files ...string) *BuildCmd {
    c.files = append(c.files, files...)
    return c
}

// TrackReference specifies the reference to compare with track files.
// Defaults to the output when not specified.
func (c *BuildCmd) TrackReference(file string) *BuildCmd {
    c.reference = file
    return c
}

// TrackExistances specifies files or directories to track for existance.
// Multiple ones are allowed.
func (c *BuildCmd) TrackExistances(fileOrDir ...string) *BuildCmd {
    c.exists = append(c.exists, fileOrDir...)
    return c
}

func (c *BuildCmd) construct() *exec.Cmd {
    var args []string

    args = append(args, c.flags...)
    args = append(args, c.uses...)

    // outputFlags can be empty
    if c.outputFlag != "" {
        args = append(args, c.outputFlag)
    }

    // again, output can be empty
    if c.output != "" {
        args = append(args, c.output)
    }

    return constructCmd(c.executable, args...)
}

func (c *BuildCmd) run() error {
    return c.construct().Run()
}

func (c *BuildCmd) modified() (bool, error) {
    if c.alwaysRun {
        return true, nil
    }

    if !c.track {
        warnUntracked(c.files, c.reference, c.exists)
    }

    // output not specified
    if c.output == "" {
        logWarn("output not specified")
        logWarn("running anyways...")
        return true, nil
    }

    // output isnt generated yet
    if _, err := os.Stat(c.output); errors.Is(err, os.ErrNotExist) {
        return true, nil
    }

    for _, file := range c.uses {
        modified, err := isModified(file, c.output)
        if err != nil {
            return false, err
        }

        if modified {
            return true, nil
        }
    }

    // extra tracking, reference falls back to the output
    if c.track {
        ref := c.reference
        if ref == "" {
            ref = c.output
        }

        return trackedModified(c.files, ref, c.exists)
    }

    return false, nil
}

// BuildCmdManually specifies a manual command.
type BuildCmdManually struct {
    executable string
    args       []string
    track      bool
    files      []string
    reference  string
    exists     []string
}

// NewBuildCmdManually creates a BuildCmdManually.
func NewBuildCmdManually() *BuildCmdManually {
    return &BuildCmdManually{}
}

// UseExecutable specifies the executable to run.
func (c *BuildCmdManually) UseExecutable(binary string) *BuildCmdManually {
    c.executable = binary
    return c
}

// UseArguments specifies the command arguments.
func (c *BuildCmdManually) UseArguments(args ...string) *BuildCmdManually {
    c.args = append(c.args, args...)
    return c
}

// Track enables or disables tracking.
func (c *BuildCmdManually) Track(flag bool) *BuildCmdManually {
    c.track = flag
    return c
}

// TrackFiles specifies files to track.
// Multiple files are allowed.
func (c *BuildCmdManually) TrackFiles(files ...string) *BuildCmdManually {
    c.files = append(c.files, files...)
    return c
}

// TrackReference specifies the reference to compare with track files.
func (c *BuildCmdManually) TrackReference(file string) *BuildCmdManually {
    c.reference = file
    return c
}

// TrackExistances specifies files or directories to track for existance.
// Multiple ones are allowed.
func (c *BuildCmdManually) TrackExistances(fileOrDir ...string) *BuildCmdManually {
    c.exists = append(c.exists, fileOrDir...)
    return c
}

func (c *BuildCmdManually) construct() *exec.Cmd {
    return constructCmd(c.executable, c.args...)
}

func (c *BuildCmdManually) run() error {
    return c.construct().Run()
}

func (c *BuildCmdManually) modified() (bool, error) {
    if !c.track {
        warnUntracked(c.files, c.reference, c.exists)
        return true, nil
    }

    if len(c.files) == 0 && c.reference == "" && len(c.exists) == 0 {
        logWarn("nothing specified for tracking")
        logWarn("running anyways...")
        return true, nil
    }

    return trackedModified(c.files, c.reference, c.exists)
}

// BuildTarget groups commands together.
type BuildTarget struct {
    cmds      []cmd
    dependsOn []*BuildTarget
    name      string
}

func NewBuildTarget() *BuildTarget {
    return &BuildTarget{}
}

// UseName specifies the target name.
// since we dont know what the variable name is
// we have to do manually provide the name
func (t *BuildTarget) UseName(name string) *BuildTarget {
    t.name = name
    return t
}

// UseCommands adds commands to the target.
// Multiple commands are allowed.
func (t *BuildTarget) UseCommands(commands ...cmd) *BuildTarget {
    t.cmds = append(t.cmds, commands...)
    return t
}

// DependsOn adds dependencies to the target.
// Multiple dependencies are allowed.
func (t *BuildTarget) DependsOn(target ...*BuildTarget) *BuildTarget {
    t.dependsOn = append(t.dependsOn, target...)
    return t
}

// Builder is responsible for traversing and executing the build graph.
type Builder struct {
    targets []*BuildTarget
    state   map[*BuildTarget]dfsState
    path    []*BuildTarget
}

// NewBuilder creates a new Builder.
func NewBuilder() *Builder {
    return &Builder{}
}

// UseTargets adds targets to the build graph.
// Multiple targets are allowed.
func (b *Builder) UseTargets(target ...*BuildTarget) *Builder {
    b.targets = append(b.targets, target...)
    return b
}

func (b *Builder) buildTarget(target *BuildTarget) error {
    switch b.state[target] {
    case dfsVisiting:
        start := 0

        for i, t := range b.path {
            if t == target {
                start = i
                break
            }
        }

        var cycle []string
        for _, t := range b.path[start:] {
            cycle = append(cycle, fmt.Sprintf("`%s`", t.name))
        }
        cycle = append(cycle, fmt.Sprintf("`%s`", target.name))

        return fmt.Errorf(
            "dependency cycle detected: %s",
            strings.Join(cycle, " -> "),
        )

    case dfsDone:
        return nil
    }

    b.state[target] = dfsVisiting
    b.path = append(b.path, target)

    // build deps first
    for _, dep := range target.dependsOn {
        err := b.buildTarget(dep)
        if err != nil {
            return err
        }
    }

    b.state[target] = dfsDone
    b.path = b.path[:len(b.path) - 1]

    // then build target
    logInfo("reaching target `%s`", target.name)

    for _, cmd := range target.cmds {
        cmdString := strings.Join(cmd.construct().Args, " ")

        // skip when unmodified
        modified, err := cmd.modified()
        if err != nil {
            logFatal("failed to check command `%s`: `%s`", cmdString, err)
            os.Exit(69)
        }

        if !modified {
            logSkip("`%s` (up to date)", cmdString)
            continue
        }

        logExecute("`%s`", cmdString)

        cmdStart := time.Now()
        if err := cmd.run(); err != nil {
            logFatal("failed to build target `%s`: `%s`", target.name, err)
            os.Exit(69)
        }
        cmdEnd := time.Since(cmdStart).Round(time.Microsecond)

        logTime("command took %v", cmdEnd)
    }

    return nil
}

// Build traverses the build graph usng DFS and executes the required commands.
// Dependency cycle are also detected. If a cycle is detected, it will reports the cycle and exits without recursively traversing forever.
// It also checks whether each command is up-to-date, and skip them to save time.
// It is intended to only called once at the end of build.go, or called last on a chained expression (since it returns nothing).
func (b *Builder) Build() {
    b.state = make(map[*BuildTarget]dfsState)
    b.path = nil

    buildStart := time.Now()
    for _, target := range b.targets {
        err := b.buildTarget(target)
        if err != nil {
            logFatal("%s", err)
            os.Exit(69)
        }
    }
    buildEnd := time.Since(buildStart).Round(time.Millisecond)

    logTime("build succeed, took %v", buildEnd)
}
