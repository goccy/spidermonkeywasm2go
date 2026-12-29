//go:build !arm64 && !amd64

package p26

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "unsafe"
)

//go:linkname Fn910 github.com/goccy/spidermonkeywasm2go/p128.Fn910
func Fn910(*base.Module, int32) int32

//go:linkname Fn973 github.com/goccy/spidermonkeywasm2go/p129.Fn973
func Fn973(*base.Module, int32, int32, int32)

//go:linkname Fn1005 github.com/goccy/spidermonkeywasm2go/p128.Fn1005
func Fn1005(*base.Module, int32, int64)

//go:linkname Fn1007 github.com/goccy/spidermonkeywasm2go/p82.Fn1007
func Fn1007(*base.Module, int32, int32, int32, int64) int64

//go:linkname Fn1011 github.com/goccy/spidermonkeywasm2go/p128.Fn1011
func Fn1011(*base.Module, int32, int32, int32) int32

//go:linkname Fn1015 github.com/goccy/spidermonkeywasm2go/p128.Fn1015
func Fn1015(*base.Module, int32, int32) int32

//go:linkname Fn1018 github.com/goccy/spidermonkeywasm2go/p125.Fn1018
func Fn1018(*base.Module, int32) int32

//go:linkname Fn1057 github.com/goccy/spidermonkeywasm2go/p41.Fn1057
func Fn1057(*base.Module, int32, int32, int32) float64

//go:linkname Fn1061 github.com/goccy/spidermonkeywasm2go/p36.Fn1061
func Fn1061(*base.Module, int32) int32

//go:linkname Fn1062 github.com/goccy/spidermonkeywasm2go/p75.Fn1062
func Fn1062(*base.Module, int32)

//go:linkname Fn2188 github.com/goccy/spidermonkeywasm2go/p49.Fn2188
func Fn2188(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn2194 github.com/goccy/spidermonkeywasm2go/p107.Fn2194
func Fn2194(*base.Module, int32, int32) int32

//go:linkname Fn2206 github.com/goccy/spidermonkeywasm2go/p121.Fn2206
func Fn2206(*base.Module, int32) int32

//go:linkname Fn2607 github.com/goccy/spidermonkeywasm2go/p107.Fn2607
func Fn2607(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2611 github.com/goccy/spidermonkeywasm2go/p103.Fn2611
func Fn2611(*base.Module, int32, int32) int32

//go:linkname Fn2612 github.com/goccy/spidermonkeywasm2go/p124.Fn2612
func Fn2612(*base.Module, int32, int32) int32

//go:linkname Fn3720 github.com/goccy/spidermonkeywasm2go/p129.Fn3720
func Fn3720(*base.Module, int32, int32, int32)

//go:linkname Fn3989 github.com/goccy/spidermonkeywasm2go/p129.Fn3989
func Fn3989(*base.Module, int32, int32) int32

//go:linkname Fn4037 github.com/goccy/spidermonkeywasm2go/p129.Fn4037
func Fn4037(*base.Module, int32, int32) int32

//go:linkname Fn4154 github.com/goccy/spidermonkeywasm2go/p100.Fn4154
func Fn4154(*base.Module, int32, int32) int32

//go:linkname Fn4273 github.com/goccy/spidermonkeywasm2go/p93.Fn4273
func Fn4273(*base.Module, int32, int32)

//go:linkname Fn4276 github.com/goccy/spidermonkeywasm2go/p53.Fn4276
func Fn4276(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn4279 github.com/goccy/spidermonkeywasm2go/p118.Fn4279
func Fn4279(*base.Module, int32, int32, int32) int32

//go:linkname Fn4293 github.com/goccy/spidermonkeywasm2go/p99.Fn4293
func Fn4293(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn4295 github.com/goccy/spidermonkeywasm2go/p104.Fn4295
func Fn4295(*base.Module, int32, int32, int64)

//go:linkname Fn4297 github.com/goccy/spidermonkeywasm2go/p115.Fn4297
func Fn4297(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4301 github.com/goccy/spidermonkeywasm2go/p108.Fn4301
func Fn4301(*base.Module, int32) int32

//go:linkname Fn4302 github.com/goccy/spidermonkeywasm2go/p104.Fn4302
func Fn4302(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4303 github.com/goccy/spidermonkeywasm2go/p88.Fn4303
func Fn4303(*base.Module, int32) int32

//go:linkname Fn6691 github.com/goccy/spidermonkeywasm2go/p128.Fn6691
func Fn6691(*base.Module, int32)

//go:linkname Fn8438 github.com/goccy/spidermonkeywasm2go/p119.Fn8438
func Fn8438(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8440 github.com/goccy/spidermonkeywasm2go/p118.Fn8440
func Fn8440(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8442 github.com/goccy/spidermonkeywasm2go/p110.Fn8442
func Fn8442(*base.Module, int32, int32, int32) int32

//go:linkname Fn8478 github.com/goccy/spidermonkeywasm2go/p107.Fn8478
func Fn8478(*base.Module, int32, int32)

//go:linkname Fn8531 github.com/goccy/spidermonkeywasm2go/p120.Fn8531
func Fn8531(*base.Module, int32, int32) int32

//go:linkname Fn8545 github.com/goccy/spidermonkeywasm2go/p92.Fn8545
func Fn8545(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn8591 github.com/goccy/spidermonkeywasm2go/p124.Fn8591
func Fn8591(*base.Module, int32)

//go:linkname Fn8593 github.com/goccy/spidermonkeywasm2go/p121.Fn8593
func Fn8593(*base.Module, int32, int32) int32

//go:linkname Fn8594 github.com/goccy/spidermonkeywasm2go/p105.Fn8594
func Fn8594(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn8614 github.com/goccy/spidermonkeywasm2go/p62.Fn8614
func Fn8614(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8646 github.com/goccy/spidermonkeywasm2go/p34.Fn8646
func Fn8646(*base.Module) int32

//go:linkname Fn8651 github.com/goccy/spidermonkeywasm2go/p126.Fn8651
func Fn8651(*base.Module, int32, int32) int32

//go:linkname Fn8654 github.com/goccy/spidermonkeywasm2go/p110.Fn8654
func Fn8654(*base.Module, int32, int32) int32

//go:linkname Fn8667 github.com/goccy/spidermonkeywasm2go/p117.Fn8667
func Fn8667(*base.Module, int32, int32) int32

//go:linkname Fn8668 github.com/goccy/spidermonkeywasm2go/p93.Fn8668
func Fn8668(*base.Module, int32, int32, int32)

//go:linkname Fn8669 github.com/goccy/spidermonkeywasm2go/p107.Fn8669
func Fn8669(*base.Module, int32, int32) int32

//go:linkname Fn8670 github.com/goccy/spidermonkeywasm2go/p83.Fn8670
func Fn8670(*base.Module, int32, int32, int32) int32

//go:linkname Fn8674 github.com/goccy/spidermonkeywasm2go/p122.Fn8674
func Fn8674(*base.Module, int32) int32

//go:linkname Fn8688 github.com/goccy/spidermonkeywasm2go/p120.Fn8688
func Fn8688(*base.Module, int32, int32) int32

//go:linkname Fn8690 github.com/goccy/spidermonkeywasm2go/p104.Fn8690
func Fn8690(*base.Module, int32, int32)

//go:linkname Fn8691 github.com/goccy/spidermonkeywasm2go/p126.Fn8691
func Fn8691(*base.Module, int32) int32

//go:linkname Fn8693 github.com/goccy/spidermonkeywasm2go/p116.Fn8693
func Fn8693(*base.Module, int32, int32)

//go:linkname Fn8695 github.com/goccy/spidermonkeywasm2go/p109.Fn8695
func Fn8695(*base.Module, int32, int32) int32

//go:linkname Fn8696 github.com/goccy/spidermonkeywasm2go/p98.Fn8696
func Fn8696(*base.Module, int32, int32, int32, int32)

//go:linkname Fn8697 github.com/goccy/spidermonkeywasm2go/p127.Fn8697
func Fn8697(*base.Module, int32)

//go:linkname Fn8702 github.com/goccy/spidermonkeywasm2go/p91.Fn8702
func Fn8702(*base.Module, int32, int32, int32) int32

//go:linkname Fn8716 github.com/goccy/spidermonkeywasm2go/p75.Fn8716
func Fn8716(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8719 github.com/goccy/spidermonkeywasm2go/p88.Fn8719
func Fn8719(*base.Module, int32, int32) int32

//go:linkname Fn8731 github.com/goccy/spidermonkeywasm2go/p116.Fn8731
func Fn8731(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn8732 github.com/goccy/spidermonkeywasm2go/p79.Fn8732
func Fn8732(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8749 github.com/goccy/spidermonkeywasm2go/p96.Fn8749
func Fn8749(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8750 github.com/goccy/spidermonkeywasm2go/p105.Fn8750
func Fn8750(*base.Module, int32, int32, int32) int32

//go:linkname Fn8754 github.com/goccy/spidermonkeywasm2go/p96.Fn8754
func Fn8754(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8758 github.com/goccy/spidermonkeywasm2go/p64.Fn8758
func Fn8758(*base.Module, int32, int32) int32

//go:linkname Fn8759 github.com/goccy/spidermonkeywasm2go/p87.Fn8759
func Fn8759(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8792 github.com/goccy/spidermonkeywasm2go/p88.Fn8792
func Fn8792(*base.Module, int32, int32)

//go:linkname Fn8839 github.com/goccy/spidermonkeywasm2go/p115.Fn8839
func Fn8839(*base.Module, int32, int32, int32) int32

//go:linkname Fn8843 github.com/goccy/spidermonkeywasm2go/p104.Fn8843
func Fn8843(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8846 github.com/goccy/spidermonkeywasm2go/p83.Fn8846
func Fn8846(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8848 github.com/goccy/spidermonkeywasm2go/p69.Fn8848
func Fn8848(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8850 github.com/goccy/spidermonkeywasm2go/p87.Fn8850
func Fn8850(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8853 github.com/goccy/spidermonkeywasm2go/p105.Fn8853
func Fn8853(*base.Module, int32, int32, int32, int32)

//go:linkname Fn8856 github.com/goccy/spidermonkeywasm2go/p117.Fn8856
func Fn8856(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8857 github.com/goccy/spidermonkeywasm2go/p106.Fn8857
func Fn8857(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8876 github.com/goccy/spidermonkeywasm2go/p121.Fn8876
func Fn8876(*base.Module, int32, int32, int32) int32

//go:linkname Fn8891 github.com/goccy/spidermonkeywasm2go/p103.Fn8891
func Fn8891(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8892 github.com/goccy/spidermonkeywasm2go/p114.Fn8892
func Fn8892(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8894 github.com/goccy/spidermonkeywasm2go/p126.Fn8894
func Fn8894(*base.Module, int32, int32, int32) int32

//go:linkname Fn8921 github.com/goccy/spidermonkeywasm2go/p117.Fn8921
func Fn8921(*base.Module, int32, int32)

//go:linkname Fn8933 github.com/goccy/spidermonkeywasm2go/p123.Fn8933
func Fn8933(*base.Module, int32, int32, int32)

//go:linkname Fn8935 github.com/goccy/spidermonkeywasm2go/p117.Fn8935
func Fn8935(*base.Module, int32, int32)

//go:linkname Fn9507 github.com/goccy/spidermonkeywasm2go/p113.Fn9507
func Fn9507(*base.Module, int32, int32) int32

//go:linkname Fn9563 github.com/goccy/spidermonkeywasm2go/p78.Fn9563
func Fn9563(*base.Module, int32, int32)

//go:linkname Fn9564 github.com/goccy/spidermonkeywasm2go/p96.Fn9564
func Fn9564(*base.Module, int32, int32, int32) int32

//go:linkname Fn9634 github.com/goccy/spidermonkeywasm2go/p58.Fn9634
func Fn9634(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn9635 github.com/goccy/spidermonkeywasm2go/p71.Fn9635
func Fn9635(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9638 github.com/goccy/spidermonkeywasm2go/p77.Fn9638
func Fn9638(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9640 github.com/goccy/spidermonkeywasm2go/p104.Fn9640
func Fn9640(*base.Module, int32, int64, int32, int32, int32)

//go:linkname Fn9643 github.com/goccy/spidermonkeywasm2go/p89.Fn9643
func Fn9643(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9644 github.com/goccy/spidermonkeywasm2go/p108.Fn9644
func Fn9644(*base.Module, int32, int32, int32, int32)

//go:linkname Fn10033 github.com/goccy/spidermonkeywasm2go/p127.Fn10033
func Fn10033(*base.Module, int32)

//go:linkname Fn10871 github.com/goccy/spidermonkeywasm2go/p87.Fn10871
func Fn10871(*base.Module, int32)

//go:linkname Fn10873 github.com/goccy/spidermonkeywasm2go/p44.Fn10873
func Fn10873(*base.Module, int32, int32) int32

//go:linkname Fn10874 github.com/goccy/spidermonkeywasm2go/p44.Fn10874
func Fn10874(*base.Module, int32, int32)

//go:linkname Fn11164 github.com/goccy/spidermonkeywasm2go/p127.Fn11164
func Fn11164(*base.Module, int32, int32, int32, int32) int32
