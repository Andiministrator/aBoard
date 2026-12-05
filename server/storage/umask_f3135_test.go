package storage

import "syscall"

func umaskSetzen(m int) int { return syscall.Umask(m) }
