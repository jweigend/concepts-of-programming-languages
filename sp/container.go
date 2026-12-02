//go:build linux

// Simple "Docker"/Container implementation by Liz Rice.

package main

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
)

// go run main.go run <cmd> <args>
func main() {
	switch os.Args[1] {
	case "run":
		run()
	case "child":
		child()
	default:
		panic("help")
	}
}

func run() {
	log.Printf("Running %v \n", os.Args[1:])

	cmd := exec.Command("/proc/self/exe", append([]string{"child"}, os.Args[2:]...)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{
		// Does not compile on OSX
		Cloneflags:   syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS,
		Unshareflags: syscall.CLONE_NEWNS,
	}

	must(cmd.Run())
}

func child() {
	log.Printf("Running %v \n", os.Args[1:])

	//cg()

	cmd := exec.Command(os.Args[2], os.Args[3:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Does not compile on OSX or Windows
	must(syscall.Sethostname([]byte("container")))
	must(syscall.Chroot("/opt/alpinefs")) // local fs
	must(os.Chdir("/"))
	must(syscall.Mount("proc", "proc", "proc", 0, ""))

	must(cmd.Run())

	must(syscall.Unmount("proc", 0))
}

// cg limits the resources of the container with a control group.
// It uses cgroup v2 (one unified hierarchy), the default on current Linux distributions.
func cg() {
	cgroup := "/sys/fs/cgroup/container"
	os.Mkdir(cgroup, 0755)
	must(os.WriteFile(filepath.Join(cgroup, "pids.max"), []byte("20"), 0644))
	// Move this process (and all its future children) into the new cgroup.
	// The empty cgroup can be removed with os.Remove(cgroup) after the container has exited.
	must(os.WriteFile(filepath.Join(cgroup, "cgroup.procs"), []byte(strconv.Itoa(os.Getpid())), 0644))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
