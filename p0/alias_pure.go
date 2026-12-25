//go:build !arm64 && !amd64

package p0

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "unsafe"
)

//go:linkname Fn163 github.com/goccy/spidermonkeywasm2go/p128.Fn163
func Fn163(*base.Module, int32, int32) int32

//go:linkname Fn1061 github.com/goccy/spidermonkeywasm2go/p36.Fn1061
func Fn1061(*base.Module, int32) int32

//go:linkname Fn1062 github.com/goccy/spidermonkeywasm2go/p75.Fn1062
func Fn1062(*base.Module, int32)

//go:linkname Fn1064 github.com/goccy/spidermonkeywasm2go/p88.Fn1064
func Fn1064(*base.Module, int32, int32) int32

//go:linkname Fn1154 github.com/goccy/spidermonkeywasm2go/p111.Fn1154
func Fn1154(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn1633 github.com/goccy/spidermonkeywasm2go/p95.Fn1633
func Fn1633(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1734 github.com/goccy/spidermonkeywasm2go/p110.Fn1734
func Fn1734(*base.Module, int32, int32, int64) int32

//go:linkname Fn1773 github.com/goccy/spidermonkeywasm2go/p129.Fn1773
func Fn1773(*base.Module, int32, int32) int32

//go:linkname Fn3508 github.com/goccy/spidermonkeywasm2go/p60.Fn3508
func Fn3508(*base.Module, int32, int32, int32)

//go:linkname Fn3524 github.com/goccy/spidermonkeywasm2go/p62.Fn3524
func Fn3524(*base.Module, int32, int32)

//go:linkname Fn4344 github.com/goccy/spidermonkeywasm2go/p36.Fn4344
func Fn4344(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4700 github.com/goccy/spidermonkeywasm2go/p101.Fn4700
func Fn4700(*base.Module, int32, int32, int64, int64) int32

//go:linkname Fn4706 github.com/goccy/spidermonkeywasm2go/p120.Fn4706
func Fn4706(*base.Module, int32, int32)

//go:linkname Fn4707 github.com/goccy/spidermonkeywasm2go/p109.Fn4707
func Fn4707(*base.Module, int32, int64, int32)

//go:linkname Fn4907 github.com/goccy/spidermonkeywasm2go/p86.Fn4907
func Fn4907(*base.Module, int32, int32, int32)

//go:linkname Fn4977 github.com/goccy/spidermonkeywasm2go/p111.Fn4977
func Fn4977(*base.Module, int32, int32, int32)

//go:linkname Fn5881 github.com/goccy/spidermonkeywasm2go/p67.Fn5881
func Fn5881(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn6684 github.com/goccy/spidermonkeywasm2go/p116.Fn6684
func Fn6684(*base.Module, int32)

//go:linkname Fn6732 github.com/goccy/spidermonkeywasm2go/p129.Fn6732
func Fn6732(*base.Module, int32)

//go:linkname Fn10873 github.com/goccy/spidermonkeywasm2go/p44.Fn10873
func Fn10873(*base.Module, int32, int32) int32

//go:linkname Fn10874 github.com/goccy/spidermonkeywasm2go/p44.Fn10874
func Fn10874(*base.Module, int32, int32)

//go:linkname Fn11088 github.com/goccy/spidermonkeywasm2go/p124.Fn11088
func Fn11088(*base.Module, int32, int32, int32) int32

//go:linkname Fn11169 github.com/goccy/spidermonkeywasm2go/p125.Fn11169
func Fn11169(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn11170 github.com/goccy/spidermonkeywasm2go/p125.Fn11170
func Fn11170(*base.Module, int32, int32, int32, int32, int32)
