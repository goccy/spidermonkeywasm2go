//go:build !arm64 && !amd64

package p9

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "unsafe"
)

//go:linkname Fn914 github.com/goccy/spidermonkeywasm2go/p128.Fn914
func Fn914(*base.Module, int32, int32) int32

//go:linkname Fn1018 github.com/goccy/spidermonkeywasm2go/p125.Fn1018
func Fn1018(*base.Module, int32) int32

//go:linkname Fn1061 github.com/goccy/spidermonkeywasm2go/p36.Fn1061
func Fn1061(*base.Module, int32) int32

//go:linkname Fn1062 github.com/goccy/spidermonkeywasm2go/p75.Fn1062
func Fn1062(*base.Module, int32)

//go:linkname Fn1064 github.com/goccy/spidermonkeywasm2go/p88.Fn1064
func Fn1064(*base.Module, int32, int32) int32

//go:linkname Fn1135 github.com/goccy/spidermonkeywasm2go/p104.Fn1135
func Fn1135(*base.Module, int32, int32) int32

//go:linkname Fn1172 github.com/goccy/spidermonkeywasm2go/p103.Fn1172
func Fn1172(*base.Module, int32, int32)

//go:linkname Fn1413 github.com/goccy/spidermonkeywasm2go/p118.Fn1413
func Fn1413(*base.Module, int32, int32)

//go:linkname Fn1422 github.com/goccy/spidermonkeywasm2go/p124.Fn1422
func Fn1422(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1535 github.com/goccy/spidermonkeywasm2go/p112.Fn1535
func Fn1535(*base.Module, int32, int32) int32

//go:linkname Fn2608 github.com/goccy/spidermonkeywasm2go/p104.Fn2608
func Fn2608(*base.Module, int32, int32) int32

//go:linkname Fn3388 github.com/goccy/spidermonkeywasm2go/p125.Fn3388
func Fn3388(*base.Module, int32, int32)

//go:linkname Fn3508 github.com/goccy/spidermonkeywasm2go/p60.Fn3508
func Fn3508(*base.Module, int32, int32, int32)

//go:linkname Fn3522 github.com/goccy/spidermonkeywasm2go/p74.Fn3522
func Fn3522(*base.Module, int32, int32, int32)

//go:linkname Fn3525 github.com/goccy/spidermonkeywasm2go/p112.Fn3525
func Fn3525(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3719 github.com/goccy/spidermonkeywasm2go/p129.Fn3719
func Fn3719(*base.Module, int32) int32

//go:linkname Fn3730 github.com/goccy/spidermonkeywasm2go/p121.Fn3730
func Fn3730(*base.Module, int32, int32)

//go:linkname Fn3820 github.com/goccy/spidermonkeywasm2go/p76.Fn3820
func Fn3820(*base.Module, int32)

//go:linkname Fn3821 github.com/goccy/spidermonkeywasm2go/p127.Fn3821
func Fn3821(*base.Module, int32)

//go:linkname Fn3850 github.com/goccy/spidermonkeywasm2go/p84.Fn3850
func Fn3850(*base.Module, int32, int32, int32) int32

//go:linkname Fn3857 github.com/goccy/spidermonkeywasm2go/p89.Fn3857
func Fn3857(*base.Module, int32, int32)

//go:linkname Fn4321 github.com/goccy/spidermonkeywasm2go/p97.Fn4321
func Fn4321(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4330 github.com/goccy/spidermonkeywasm2go/p99.Fn4330
func Fn4330(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn4354 github.com/goccy/spidermonkeywasm2go/p127.Fn4354
func Fn4354(*base.Module, int32) int32

//go:linkname Fn4375 github.com/goccy/spidermonkeywasm2go/p59.Fn4375
func Fn4375(*base.Module, int32, int32) int32

//go:linkname Fn4486 github.com/goccy/spidermonkeywasm2go/p105.Fn4486
func Fn4486(*base.Module, int32, int32)

//go:linkname Fn4487 github.com/goccy/spidermonkeywasm2go/p115.Fn4487
func Fn4487(*base.Module, int32, int32, int32)

//go:linkname Fn4698 github.com/goccy/spidermonkeywasm2go/p105.Fn4698
func Fn4698(*base.Module, int32, int32)

//go:linkname Fn4699 github.com/goccy/spidermonkeywasm2go/p124.Fn4699
func Fn4699(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4723 github.com/goccy/spidermonkeywasm2go/p74.Fn4723
func Fn4723(*base.Module, int32, int32)

//go:linkname Fn4907 github.com/goccy/spidermonkeywasm2go/p86.Fn4907
func Fn4907(*base.Module, int32, int32, int32)

//go:linkname Fn4921 github.com/goccy/spidermonkeywasm2go/p75.Fn4921
func Fn4921(*base.Module, int32, int32)

//go:linkname Fn4922 github.com/goccy/spidermonkeywasm2go/p123.Fn4922
func Fn4922(*base.Module, int32, int32) int32

//go:linkname Fn4930 github.com/goccy/spidermonkeywasm2go/p121.Fn4930
func Fn4930(*base.Module, int32, int32) int32

//go:linkname Fn4934 github.com/goccy/spidermonkeywasm2go/p120.Fn4934
func Fn4934(*base.Module, int32)

//go:linkname Fn4935 github.com/goccy/spidermonkeywasm2go/p124.Fn4935
func Fn4935(*base.Module, int32) int32

//go:linkname Fn4936 github.com/goccy/spidermonkeywasm2go/p123.Fn4936
func Fn4936(*base.Module, int32, int32)

//go:linkname Fn4937 github.com/goccy/spidermonkeywasm2go/p127.Fn4937
func Fn4937(*base.Module, int32) int32

//go:linkname Fn4941 github.com/goccy/spidermonkeywasm2go/p83.Fn4941
func Fn4941(*base.Module, int32, int32, int32) int32

//go:linkname Fn4943 github.com/goccy/spidermonkeywasm2go/p83.Fn4943
func Fn4943(*base.Module, int32, int32, int32) int64

//go:linkname Fn4949 github.com/goccy/spidermonkeywasm2go/p88.Fn4949
func Fn4949(*base.Module, int32, int32, int32)

//go:linkname Fn4977 github.com/goccy/spidermonkeywasm2go/p111.Fn4977
func Fn4977(*base.Module, int32, int32, int32)

//go:linkname Fn5132 github.com/goccy/spidermonkeywasm2go/p129.Fn5132
func Fn5132(*base.Module, int32, int32) int32

//go:linkname Fn5133 github.com/goccy/spidermonkeywasm2go/p125.Fn5133
func Fn5133(*base.Module, int32, int32) int32

//go:linkname Fn5685 github.com/goccy/spidermonkeywasm2go/p95.Fn5685
func Fn5685(*base.Module, int32, int32) int32

//go:linkname Fn6691 github.com/goccy/spidermonkeywasm2go/p128.Fn6691
func Fn6691(*base.Module, int32)

//go:linkname Fn6735 github.com/goccy/spidermonkeywasm2go/p106.Fn6735
func Fn6735(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6871 github.com/goccy/spidermonkeywasm2go/p102.Fn6871
func Fn6871(*base.Module, int32, int32) int32

//go:linkname Fn6875 github.com/goccy/spidermonkeywasm2go/p109.Fn6875
func Fn6875(*base.Module, int32, int32) int32

//go:linkname Fn6978 github.com/goccy/spidermonkeywasm2go/p67.Fn6978
func Fn6978(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7052 github.com/goccy/spidermonkeywasm2go/p127.Fn7052
func Fn7052(*base.Module, int32, int32, int32) int32

//go:linkname Fn7053 github.com/goccy/spidermonkeywasm2go/p127.Fn7053
func Fn7053(*base.Module, int32, int32, int32)

//go:linkname Fn7056 github.com/goccy/spidermonkeywasm2go/p68.Fn7056
func Fn7056(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7057 github.com/goccy/spidermonkeywasm2go/p68.Fn7057
func Fn7057(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7060 github.com/goccy/spidermonkeywasm2go/p129.Fn7060
func Fn7060(*base.Module, int32, int32) int32

//go:linkname Fn7062 github.com/goccy/spidermonkeywasm2go/p101.Fn7062
func Fn7062(*base.Module, int32, int32, int32)

//go:linkname Fn7063 github.com/goccy/spidermonkeywasm2go/p46.Fn7063
func Fn7063(*base.Module, int32) int32

//go:linkname Fn7067 github.com/goccy/spidermonkeywasm2go/p106.Fn7067
func Fn7067(*base.Module, int32, int32) int32

//go:linkname Fn7069 github.com/goccy/spidermonkeywasm2go/p108.Fn7069
func Fn7069(*base.Module, int32) int32

//go:linkname Fn7074 github.com/goccy/spidermonkeywasm2go/p91.Fn7074
func Fn7074(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7079 github.com/goccy/spidermonkeywasm2go/p115.Fn7079
func Fn7079(*base.Module, int32, int32, int32) int32

//go:linkname Fn7080 github.com/goccy/spidermonkeywasm2go/p110.Fn7080
func Fn7080(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7120 github.com/goccy/spidermonkeywasm2go/p93.Fn7120
func Fn7120(*base.Module, int32, int32, int32) int32

//go:linkname Fn7121 github.com/goccy/spidermonkeywasm2go/p84.Fn7121
func Fn7121(*base.Module, int32, int32)

//go:linkname Fn7150 github.com/goccy/spidermonkeywasm2go/p56.Fn7150
func Fn7150(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7349 github.com/goccy/spidermonkeywasm2go/p91.Fn7349
func Fn7349(*base.Module, int32, int32) int32

//go:linkname Fn7354 github.com/goccy/spidermonkeywasm2go/p78.Fn7354
func Fn7354(*base.Module, int32, int32) int32

//go:linkname Fn7355 github.com/goccy/spidermonkeywasm2go/p108.Fn7355
func Fn7355(*base.Module, int32, int32) int32

//go:linkname Fn7356 github.com/goccy/spidermonkeywasm2go/p95.Fn7356
func Fn7356(*base.Module, int32, int32) int32

//go:linkname Fn7358 github.com/goccy/spidermonkeywasm2go/p76.Fn7358
func Fn7358(*base.Module, int32) int32

//go:linkname Fn7360 github.com/goccy/spidermonkeywasm2go/p103.Fn7360
func Fn7360(*base.Module, int32) int32

//go:linkname Fn7361 github.com/goccy/spidermonkeywasm2go/p90.Fn7361
func Fn7361(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7388 github.com/goccy/spidermonkeywasm2go/p103.Fn7388
func Fn7388(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7416 github.com/goccy/spidermonkeywasm2go/p105.Fn7416
func Fn7416(*base.Module, int32, int32) int32

//go:linkname Fn7417 github.com/goccy/spidermonkeywasm2go/p85.Fn7417
func Fn7417(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7418 github.com/goccy/spidermonkeywasm2go/p66.Fn7418
func Fn7418(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7420 github.com/goccy/spidermonkeywasm2go/p101.Fn7420
func Fn7420(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7421 github.com/goccy/spidermonkeywasm2go/p83.Fn7421
func Fn7421(*base.Module, int32, int32, int32) int32

//go:linkname Fn7422 github.com/goccy/spidermonkeywasm2go/p97.Fn7422
func Fn7422(*base.Module, int32, int32, int32) int32

//go:linkname Fn7424 github.com/goccy/spidermonkeywasm2go/p96.Fn7424
func Fn7424(*base.Module, int32, int32) int32

//go:linkname Fn10873 github.com/goccy/spidermonkeywasm2go/p44.Fn10873
func Fn10873(*base.Module, int32, int32) int32

//go:linkname Fn10874 github.com/goccy/spidermonkeywasm2go/p44.Fn10874
func Fn10874(*base.Module, int32, int32)

//go:linkname Fn11080 github.com/goccy/spidermonkeywasm2go/p123.Fn11080
func Fn11080(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11123 github.com/goccy/spidermonkeywasm2go/p122.Fn11123
func Fn11123(*base.Module, int32, int32, int32) int32
