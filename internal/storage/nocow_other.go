//go:build !linux

package storage

func applyBtrfsNoCOW(_ string) {}
