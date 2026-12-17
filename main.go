package main

import (
	"fmt"
	"reflect"
	"unsafe"

	"github.com/golang/glog"
)

func main() {
	glog.Info("arc-test-component-c release-4.20")
	fmt.Println(reflect.TypeOf(glog.Info).Kind(), unsafe.Sizeof(uintptr(0)))
}
