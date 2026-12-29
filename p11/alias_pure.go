//go:build !arm64 && !amd64

package p11

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "unsafe"
)

//go:linkname Fn209 github.com/goccy/spidermonkeywasm2go/p99.Fn209
func Fn209(*base.Module, float64) float64

//go:linkname Fn578 github.com/goccy/spidermonkeywasm2go/p87.Fn578
func Fn578(*base.Module, float64, float64) float64

//go:linkname Fn914 github.com/goccy/spidermonkeywasm2go/p128.Fn914
func Fn914(*base.Module, int32, int32) int32

//go:linkname Fn918 github.com/goccy/spidermonkeywasm2go/p129.Fn918
func Fn918(*base.Module, int32, int64, int32) int32

//go:linkname Fn927 github.com/goccy/spidermonkeywasm2go/p129.Fn927
func Fn927(*base.Module, int32) int32

//go:linkname Fn965 github.com/goccy/spidermonkeywasm2go/p120.Fn965
func Fn965(*base.Module, int32) int32

//go:linkname Fn973 github.com/goccy/spidermonkeywasm2go/p129.Fn973
func Fn973(*base.Module, int32, int32, int32)

//go:linkname Fn976 github.com/goccy/spidermonkeywasm2go/p123.Fn976
func Fn976(*base.Module, int32, int32)

//go:linkname Fn977 github.com/goccy/spidermonkeywasm2go/p129.Fn977
func Fn977(*base.Module, int32, int32) int32

//go:linkname Fn985 github.com/goccy/spidermonkeywasm2go/p122.Fn985
func Fn985(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1018 github.com/goccy/spidermonkeywasm2go/p125.Fn1018
func Fn1018(*base.Module, int32) int32

//go:linkname Fn1027 github.com/goccy/spidermonkeywasm2go/p127.Fn1027
func Fn1027(*base.Module, int32) int32

//go:linkname Fn1028 github.com/goccy/spidermonkeywasm2go/p129.Fn1028
func Fn1028(*base.Module, int32)

//go:linkname Fn1044 github.com/goccy/spidermonkeywasm2go/p116.Fn1044
func Fn1044(*base.Module, int32) int32

//go:linkname Fn1052 github.com/goccy/spidermonkeywasm2go/p75.Fn1052
func Fn1052(*base.Module, int32, int32, int32) int32

//go:linkname Fn1061 github.com/goccy/spidermonkeywasm2go/p36.Fn1061
func Fn1061(*base.Module, int32) int32

//go:linkname Fn1062 github.com/goccy/spidermonkeywasm2go/p75.Fn1062
func Fn1062(*base.Module, int32)

//go:linkname Fn1130 github.com/goccy/spidermonkeywasm2go/p92.Fn1130
func Fn1130(*base.Module, int32, int32, int32) int32

//go:linkname Fn1409 github.com/goccy/spidermonkeywasm2go/p100.Fn1409
func Fn1409(*base.Module, int32, int32) int32

//go:linkname Fn1422 github.com/goccy/spidermonkeywasm2go/p124.Fn1422
func Fn1422(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1423 github.com/goccy/spidermonkeywasm2go/p77.Fn1423
func Fn1423(*base.Module, int32, int32) int32

//go:linkname Fn1535 github.com/goccy/spidermonkeywasm2go/p112.Fn1535
func Fn1535(*base.Module, int32, int32) int32

//go:linkname Fn2034 github.com/goccy/spidermonkeywasm2go/p129.Fn2034
func Fn2034(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn2133 github.com/goccy/spidermonkeywasm2go/p32.Fn2133
func Fn2133(*base.Module, int32)

//go:linkname Fn2519 github.com/goccy/spidermonkeywasm2go/p120.Fn2519
func Fn2519(*base.Module, int32, int32)

//go:linkname Fn2608 github.com/goccy/spidermonkeywasm2go/p104.Fn2608
func Fn2608(*base.Module, int32, int32) int32

//go:linkname Fn2609 github.com/goccy/spidermonkeywasm2go/p116.Fn2609
func Fn2609(*base.Module, int32, int32)

//go:linkname Fn2610 github.com/goccy/spidermonkeywasm2go/p115.Fn2610
func Fn2610(*base.Module, int32)

//go:linkname Fn2611 github.com/goccy/spidermonkeywasm2go/p103.Fn2611
func Fn2611(*base.Module, int32, int32) int32

//go:linkname Fn2612 github.com/goccy/spidermonkeywasm2go/p124.Fn2612
func Fn2612(*base.Module, int32, int32) int32

//go:linkname Fn2954 github.com/goccy/spidermonkeywasm2go/p100.Fn2954
func Fn2954(*base.Module, int32, int32) int32

//go:linkname Fn3273 github.com/goccy/spidermonkeywasm2go/p120.Fn3273
func Fn3273(*base.Module, int32, int32) int32

//go:linkname Fn3281 github.com/goccy/spidermonkeywasm2go/p47.Fn3281
func Fn3281(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3385 github.com/goccy/spidermonkeywasm2go/p124.Fn3385
func Fn3385(*base.Module, int32)

//go:linkname Fn3386 github.com/goccy/spidermonkeywasm2go/p121.Fn3386
func Fn3386(*base.Module, int32)

//go:linkname Fn3388 github.com/goccy/spidermonkeywasm2go/p125.Fn3388
func Fn3388(*base.Module, int32, int32)

//go:linkname Fn3392 github.com/goccy/spidermonkeywasm2go/p128.Fn3392
func Fn3392(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3394 github.com/goccy/spidermonkeywasm2go/p70.Fn3394
func Fn3394(*base.Module, int32, int32, int32) int32

//go:linkname Fn3413 github.com/goccy/spidermonkeywasm2go/p87.Fn3413
func Fn3413(*base.Module, int32)

//go:linkname Fn3435 github.com/goccy/spidermonkeywasm2go/p93.Fn3435
func Fn3435(*base.Module, int32)

//go:linkname Fn3436 github.com/goccy/spidermonkeywasm2go/p70.Fn3436
func Fn3436(*base.Module, int32, int64, int32, int32)

//go:linkname Fn3469 github.com/goccy/spidermonkeywasm2go/p128.Fn3469
func Fn3469(*base.Module, float64) float64

//go:linkname Fn3478 github.com/goccy/spidermonkeywasm2go/p103.Fn3478
func Fn3478(*base.Module, int32, int32, int32) int32

//go:linkname Fn3480 github.com/goccy/spidermonkeywasm2go/p122.Fn3480
func Fn3480(*base.Module, int32, int32) int32

//go:linkname Fn3513 github.com/goccy/spidermonkeywasm2go/p121.Fn3513
func Fn3513(*base.Module, int32, int32)

//go:linkname Fn3678 github.com/goccy/spidermonkeywasm2go/p110.Fn3678
func Fn3678(*base.Module, int32, int32, int32)

//go:linkname Fn3680 github.com/goccy/spidermonkeywasm2go/p109.Fn3680
func Fn3680(*base.Module, int32) int32

//go:linkname Fn3690 github.com/goccy/spidermonkeywasm2go/p87.Fn3690
func Fn3690(*base.Module, int32)

//go:linkname Fn3693 github.com/goccy/spidermonkeywasm2go/p108.Fn3693
func Fn3693(*base.Module, int32, int32)

//go:linkname Fn3694 github.com/goccy/spidermonkeywasm2go/p9.Fn3694
func Fn3694(*base.Module, int32, int32, int32)

//go:linkname Fn3696 github.com/goccy/spidermonkeywasm2go/p119.Fn3696
func Fn3696(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3697 github.com/goccy/spidermonkeywasm2go/p106.Fn3697
func Fn3697(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3698 github.com/goccy/spidermonkeywasm2go/p63.Fn3698
func Fn3698(*base.Module, int32, int32, float64, int32)

//go:linkname Fn3700 github.com/goccy/spidermonkeywasm2go/p98.Fn3700
func Fn3700(*base.Module, int32, int32, int32) int32

//go:linkname Fn3719 github.com/goccy/spidermonkeywasm2go/p129.Fn3719
func Fn3719(*base.Module, int32) int32

//go:linkname Fn3720 github.com/goccy/spidermonkeywasm2go/p129.Fn3720
func Fn3720(*base.Module, int32, int32, int32)

//go:linkname Fn3727 github.com/goccy/spidermonkeywasm2go/p93.Fn3727
func Fn3727(*base.Module, int32)

//go:linkname Fn3730 github.com/goccy/spidermonkeywasm2go/p121.Fn3730
func Fn3730(*base.Module, int32, int32)

//go:linkname Fn3783 github.com/goccy/spidermonkeywasm2go/p104.Fn3783
func Fn3783(*base.Module, int32, int32) int32

//go:linkname Fn3784 github.com/goccy/spidermonkeywasm2go/p95.Fn3784
func Fn3784(*base.Module, int32, int32) int32

//go:linkname Fn3786 github.com/goccy/spidermonkeywasm2go/p47.Fn3786
func Fn3786(*base.Module, int32, int32) int32

//go:linkname Fn3789 github.com/goccy/spidermonkeywasm2go/p110.Fn3789
func Fn3789(*base.Module, int32, int32) int32

//go:linkname Fn3791 github.com/goccy/spidermonkeywasm2go/p101.Fn3791
func Fn3791(*base.Module, int32, int32) int32

//go:linkname Fn3795 github.com/goccy/spidermonkeywasm2go/p108.Fn3795
func Fn3795(*base.Module, int32, int32)

//go:linkname Fn3796 github.com/goccy/spidermonkeywasm2go/p90.Fn3796
func Fn3796(*base.Module, int32, int32, int32)

//go:linkname Fn3841 github.com/goccy/spidermonkeywasm2go/p33.Fn3841
func Fn3841(*base.Module, int32, int32, int32)

//go:linkname Fn3869 github.com/goccy/spidermonkeywasm2go/p98.Fn3869
func Fn3869(*base.Module, int32, int32, int32) int32

//go:linkname Fn4934 github.com/goccy/spidermonkeywasm2go/p120.Fn4934
func Fn4934(*base.Module, int32)

//go:linkname Fn5250 github.com/goccy/spidermonkeywasm2go/p116.Fn5250
func Fn5250(*base.Module, int32)

//go:linkname Fn5309 github.com/goccy/spidermonkeywasm2go/p81.Fn5309
func Fn5309(*base.Module, int32, int32, int32) int32

//go:linkname Fn5311 github.com/goccy/spidermonkeywasm2go/p119.Fn5311
func Fn5311(*base.Module, int32, int32, int32) int32

//go:linkname Fn5313 github.com/goccy/spidermonkeywasm2go/p77.Fn5313
func Fn5313(*base.Module, int32)

//go:linkname Fn5445 github.com/goccy/spidermonkeywasm2go/p128.Fn5445
func Fn5445(*base.Module, int32, int32, int32)

//go:linkname Fn5620 github.com/goccy/spidermonkeywasm2go/p116.Fn5620
func Fn5620(*base.Module, int32)

//go:linkname Fn6440 github.com/goccy/spidermonkeywasm2go/p86.Fn6440
func Fn6440(*base.Module, int32)

//go:linkname Fn6653 github.com/goccy/spidermonkeywasm2go/p66.Fn6653
func Fn6653(*base.Module, int32)

//go:linkname Fn6684 github.com/goccy/spidermonkeywasm2go/p116.Fn6684
func Fn6684(*base.Module, int32)

//go:linkname Fn6691 github.com/goccy/spidermonkeywasm2go/p128.Fn6691
func Fn6691(*base.Module, int32)

//go:linkname Fn7120 github.com/goccy/spidermonkeywasm2go/p93.Fn7120
func Fn7120(*base.Module, int32, int32, int32) int32

//go:linkname Fn7121 github.com/goccy/spidermonkeywasm2go/p84.Fn7121
func Fn7121(*base.Module, int32, int32)

//go:linkname Fn7175 github.com/goccy/spidermonkeywasm2go/p108.Fn7175
func Fn7175(*base.Module, int32, int32, int32, int32)

//go:linkname Fn7353 github.com/goccy/spidermonkeywasm2go/p121.Fn7353
func Fn7353(*base.Module, int32)

//go:linkname Fn8667 github.com/goccy/spidermonkeywasm2go/p117.Fn8667
func Fn8667(*base.Module, int32, int32) int32

//go:linkname Fn8668 github.com/goccy/spidermonkeywasm2go/p93.Fn8668
func Fn8668(*base.Module, int32, int32, int32)

//go:linkname Fn8669 github.com/goccy/spidermonkeywasm2go/p107.Fn8669
func Fn8669(*base.Module, int32, int32) int32

//go:linkname Fn8671 github.com/goccy/spidermonkeywasm2go/p105.Fn8671
func Fn8671(*base.Module, int32, int32) int32

//go:linkname Fn8674 github.com/goccy/spidermonkeywasm2go/p122.Fn8674
func Fn8674(*base.Module, int32) int32

//go:linkname Fn8695 github.com/goccy/spidermonkeywasm2go/p109.Fn8695
func Fn8695(*base.Module, int32, int32) int32

//go:linkname Fn8699 github.com/goccy/spidermonkeywasm2go/p121.Fn8699
func Fn8699(*base.Module, int32) int32

//go:linkname Fn8745 github.com/goccy/spidermonkeywasm2go/p103.Fn8745
func Fn8745(*base.Module, int32, int32, int32) int32

//go:linkname Fn8929 github.com/goccy/spidermonkeywasm2go/p128.Fn8929
func Fn8929(*base.Module, int32)

//go:linkname Fn10873 github.com/goccy/spidermonkeywasm2go/p44.Fn10873
func Fn10873(*base.Module, int32, int32) int32

//go:linkname Fn10874 github.com/goccy/spidermonkeywasm2go/p44.Fn10874
func Fn10874(*base.Module, int32, int32)

//go:linkname Fn10906 github.com/goccy/spidermonkeywasm2go/p44.Fn10906
func Fn10906(*base.Module, int32, int32, int32) int32

//go:linkname Fn11080 github.com/goccy/spidermonkeywasm2go/p123.Fn11080
func Fn11080(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11094 github.com/goccy/spidermonkeywasm2go/p126.Fn11094
func Fn11094(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
