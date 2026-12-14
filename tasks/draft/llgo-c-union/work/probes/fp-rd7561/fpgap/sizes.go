package main

import "unsafe"

func unsafeSizeofFF() uintptr  { var u FF; return unsafe.Sizeof(u) }
func alignofFF() uintptr       { var u FF; return unsafe.Alignof(u) }
func offKFU(s *KF) uintptr     { return unsafe.Offsetof(s.U) }
func sizeofKF() uintptr        { var s KF; return unsafe.Sizeof(s) }
func sizeofKFT(s *KFT) uintptr { return unsafe.Sizeof(*s) }
