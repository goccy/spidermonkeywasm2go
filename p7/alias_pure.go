//go:build !arm64 && !amd64

package p7

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "unsafe"
)

//go:linkname Fn918 github.com/goccy/spidermonkeywasm2go/p129.Fn918
func Fn918(*base.Module, int32, int64, int32) int32

//go:linkname Fn927 github.com/goccy/spidermonkeywasm2go/p129.Fn927
func Fn927(*base.Module, int32) int32

//go:linkname Fn976 github.com/goccy/spidermonkeywasm2go/p123.Fn976
func Fn976(*base.Module, int32, int32)

//go:linkname Fn985 github.com/goccy/spidermonkeywasm2go/p122.Fn985
func Fn985(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn990 github.com/goccy/spidermonkeywasm2go/p126.Fn990
func Fn990(*base.Module, int32)

//go:linkname Fn1018 github.com/goccy/spidermonkeywasm2go/p125.Fn1018
func Fn1018(*base.Module, int32) int32

//go:linkname Fn1027 github.com/goccy/spidermonkeywasm2go/p127.Fn1027
func Fn1027(*base.Module, int32) int32

//go:linkname Fn1028 github.com/goccy/spidermonkeywasm2go/p129.Fn1028
func Fn1028(*base.Module, int32)

//go:linkname Fn1044 github.com/goccy/spidermonkeywasm2go/p116.Fn1044
func Fn1044(*base.Module, int32) int32

//go:linkname Fn1046 github.com/goccy/spidermonkeywasm2go/p123.Fn1046
func Fn1046(*base.Module, int32) int32

//go:linkname Fn1061 github.com/goccy/spidermonkeywasm2go/p36.Fn1061
func Fn1061(*base.Module, int32) int32

//go:linkname Fn1062 github.com/goccy/spidermonkeywasm2go/p75.Fn1062
func Fn1062(*base.Module, int32)

//go:linkname Fn1130 github.com/goccy/spidermonkeywasm2go/p92.Fn1130
func Fn1130(*base.Module, int32, int32, int32) int32

//go:linkname Fn2608 github.com/goccy/spidermonkeywasm2go/p104.Fn2608
func Fn2608(*base.Module, int32, int32) int32

//go:linkname Fn3423 github.com/goccy/spidermonkeywasm2go/p47.Fn3423
func Fn3423(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3473 github.com/goccy/spidermonkeywasm2go/p128.Fn3473
func Fn3473(*base.Module, int32, int32) int32

//go:linkname Fn3732 github.com/goccy/spidermonkeywasm2go/p103.Fn3732
func Fn3732(*base.Module, int32, int32, int32)

//go:linkname Fn3733 github.com/goccy/spidermonkeywasm2go/p104.Fn3733
func Fn3733(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn3734 github.com/goccy/spidermonkeywasm2go/p103.Fn3734
func Fn3734(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn3735 github.com/goccy/spidermonkeywasm2go/p103.Fn3735
func Fn3735(*base.Module, int32, int32) int32

//go:linkname Fn3736 github.com/goccy/spidermonkeywasm2go/p104.Fn3736
func Fn3736(*base.Module, int32, int32) int32

//go:linkname Fn3737 github.com/goccy/spidermonkeywasm2go/p99.Fn3737
func Fn3737(*base.Module, int32, int32) int32

//go:linkname Fn3738 github.com/goccy/spidermonkeywasm2go/p90.Fn3738
func Fn3738(*base.Module, int32, int32) int32

//go:linkname Fn3739 github.com/goccy/spidermonkeywasm2go/p105.Fn3739
func Fn3739(*base.Module, int32, int32) int32

//go:linkname Fn3740 github.com/goccy/spidermonkeywasm2go/p106.Fn3740
func Fn3740(*base.Module, int32, int32) int32

//go:linkname Fn3742 github.com/goccy/spidermonkeywasm2go/p105.Fn3742
func Fn3742(*base.Module, int32, int32) int32

//go:linkname Fn3743 github.com/goccy/spidermonkeywasm2go/p101.Fn3743
func Fn3743(*base.Module, int32, int32) int32

//go:linkname Fn3744 github.com/goccy/spidermonkeywasm2go/p102.Fn3744
func Fn3744(*base.Module, int32, int32) int32

//go:linkname Fn3746 github.com/goccy/spidermonkeywasm2go/p24.Fn3746
func Fn3746(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5132 github.com/goccy/spidermonkeywasm2go/p129.Fn5132
func Fn5132(*base.Module, int32, int32) int32

//go:linkname Fn5133 github.com/goccy/spidermonkeywasm2go/p125.Fn5133
func Fn5133(*base.Module, int32, int32) int32

//go:linkname Fn7050 github.com/goccy/spidermonkeywasm2go/p128.Fn7050
func Fn7050(*base.Module, int32, int32, int32) int32

//go:linkname Fn7060 github.com/goccy/spidermonkeywasm2go/p129.Fn7060
func Fn7060(*base.Module, int32, int32) int32

//go:linkname Fn7079 github.com/goccy/spidermonkeywasm2go/p115.Fn7079
func Fn7079(*base.Module, int32, int32, int32) int32

//go:linkname Fn7080 github.com/goccy/spidermonkeywasm2go/p110.Fn7080
func Fn7080(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7081 github.com/goccy/spidermonkeywasm2go/p116.Fn7081
func Fn7081(*base.Module, int32, int32) int32

//go:linkname Fn7082 github.com/goccy/spidermonkeywasm2go/p129.Fn7082
func Fn7082(*base.Module, int32, int32) int32

//go:linkname Fn7119 github.com/goccy/spidermonkeywasm2go/p108.Fn7119
func Fn7119(*base.Module, int32, int32, int64) int32

//go:linkname Fn7123 github.com/goccy/spidermonkeywasm2go/p97.Fn7123
func Fn7123(*base.Module, int32, int64, int32) int32

//go:linkname Fn7124 github.com/goccy/spidermonkeywasm2go/p129.Fn7124
func Fn7124(*base.Module, int32, int32) int32

//go:linkname Fn7152 github.com/goccy/spidermonkeywasm2go/p104.Fn7152
func Fn7152(*base.Module, int32, int32) int32

//go:linkname Fn7153 github.com/goccy/spidermonkeywasm2go/p103.Fn7153
func Fn7153(*base.Module, int32, int32) int32

//go:linkname Fn7154 github.com/goccy/spidermonkeywasm2go/p119.Fn7154
func Fn7154(*base.Module, int32, int32, int32) int32

//go:linkname Fn7156 github.com/goccy/spidermonkeywasm2go/p100.Fn7156
func Fn7156(*base.Module, int32, int32) int32

//go:linkname Fn7157 github.com/goccy/spidermonkeywasm2go/p106.Fn7157
func Fn7157(*base.Module, int32, int32) int32

//go:linkname Fn7158 github.com/goccy/spidermonkeywasm2go/p102.Fn7158
func Fn7158(*base.Module, int32, int32) int32

//go:linkname Fn7159 github.com/goccy/spidermonkeywasm2go/p91.Fn7159
func Fn7159(*base.Module, int32, int32, int32) int32

//go:linkname Fn7160 github.com/goccy/spidermonkeywasm2go/p103.Fn7160
func Fn7160(*base.Module, int32, int32) int32

//go:linkname Fn7161 github.com/goccy/spidermonkeywasm2go/p123.Fn7161
func Fn7161(*base.Module, int32, int32) int32

//go:linkname Fn7385 github.com/goccy/spidermonkeywasm2go/p98.Fn7385
func Fn7385(*base.Module, int32, int32) int32

//go:linkname Fn7387 github.com/goccy/spidermonkeywasm2go/p110.Fn7387
func Fn7387(*base.Module, int32, int32, int32, int64, int64) int32

//go:linkname Fn7388 github.com/goccy/spidermonkeywasm2go/p103.Fn7388
func Fn7388(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7399 github.com/goccy/spidermonkeywasm2go/p88.Fn7399
func Fn7399(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7401 github.com/goccy/spidermonkeywasm2go/p86.Fn7401
func Fn7401(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7402 github.com/goccy/spidermonkeywasm2go/p89.Fn7402
func Fn7402(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7403 github.com/goccy/spidermonkeywasm2go/p100.Fn7403
func Fn7403(*base.Module, int32, int32, int32) int32

//go:linkname Fn7406 github.com/goccy/spidermonkeywasm2go/p81.Fn7406
func Fn7406(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7408 github.com/goccy/spidermonkeywasm2go/p102.Fn7408
func Fn7408(*base.Module, int32, int32, int64, int32) int32

//go:linkname Fn7409 github.com/goccy/spidermonkeywasm2go/p93.Fn7409
func Fn7409(*base.Module, int32, int32, int32) int32

//go:linkname Fn7410 github.com/goccy/spidermonkeywasm2go/p87.Fn7410
func Fn7410(*base.Module, int32, int32, int32) int32

//go:linkname Fn10873 github.com/goccy/spidermonkeywasm2go/p44.Fn10873
func Fn10873(*base.Module, int32, int32) int32

//go:linkname Fn10874 github.com/goccy/spidermonkeywasm2go/p44.Fn10874
func Fn10874(*base.Module, int32, int32)

//go:linkname Fn11044 github.com/goccy/spidermonkeywasm2go/p118.Fn11044
func Fn11044(*base.Module, int32, int32, int32) int32

//go:linkname Fn11080 github.com/goccy/spidermonkeywasm2go/p123.Fn11080
func Fn11080(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11123 github.com/goccy/spidermonkeywasm2go/p122.Fn11123
func Fn11123(*base.Module, int32, int32, int32) int32
