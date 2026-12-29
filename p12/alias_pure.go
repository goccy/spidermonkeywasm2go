//go:build !arm64 && !amd64

package p12

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "unsafe"
)

//go:linkname Fn914 github.com/goccy/spidermonkeywasm2go/p128.Fn914
func Fn914(*base.Module, int32, int32) int32

//go:linkname Fn918 github.com/goccy/spidermonkeywasm2go/p129.Fn918
func Fn918(*base.Module, int32, int64, int32) int32

//go:linkname Fn927 github.com/goccy/spidermonkeywasm2go/p129.Fn927
func Fn927(*base.Module, int32) int32

//go:linkname Fn973 github.com/goccy/spidermonkeywasm2go/p129.Fn973
func Fn973(*base.Module, int32, int32, int32)

//go:linkname Fn976 github.com/goccy/spidermonkeywasm2go/p123.Fn976
func Fn976(*base.Module, int32, int32)

//go:linkname Fn985 github.com/goccy/spidermonkeywasm2go/p122.Fn985
func Fn985(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1013 github.com/goccy/spidermonkeywasm2go/p129.Fn1013
func Fn1013(*base.Module, int32, int32) int32

//go:linkname Fn1014 github.com/goccy/spidermonkeywasm2go/p117.Fn1014
func Fn1014(*base.Module, int32, int32) int32

//go:linkname Fn1015 github.com/goccy/spidermonkeywasm2go/p128.Fn1015
func Fn1015(*base.Module, int32, int32) int32

//go:linkname Fn1018 github.com/goccy/spidermonkeywasm2go/p125.Fn1018
func Fn1018(*base.Module, int32) int32

//go:linkname Fn1023 github.com/goccy/spidermonkeywasm2go/p85.Fn1023
func Fn1023(*base.Module, int32, int32) int32

//go:linkname Fn1027 github.com/goccy/spidermonkeywasm2go/p127.Fn1027
func Fn1027(*base.Module, int32) int32

//go:linkname Fn1028 github.com/goccy/spidermonkeywasm2go/p129.Fn1028
func Fn1028(*base.Module, int32)

//go:linkname Fn1044 github.com/goccy/spidermonkeywasm2go/p116.Fn1044
func Fn1044(*base.Module, int32) int32

//go:linkname Fn1061 github.com/goccy/spidermonkeywasm2go/p36.Fn1061
func Fn1061(*base.Module, int32) int32

//go:linkname Fn1062 github.com/goccy/spidermonkeywasm2go/p75.Fn1062
func Fn1062(*base.Module, int32)

//go:linkname Fn1064 github.com/goccy/spidermonkeywasm2go/p88.Fn1064
func Fn1064(*base.Module, int32, int32) int32

//go:linkname Fn1135 github.com/goccy/spidermonkeywasm2go/p104.Fn1135
func Fn1135(*base.Module, int32, int32) int32

//go:linkname Fn1413 github.com/goccy/spidermonkeywasm2go/p118.Fn1413
func Fn1413(*base.Module, int32, int32)

//go:linkname Fn1422 github.com/goccy/spidermonkeywasm2go/p124.Fn1422
func Fn1422(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1536 github.com/goccy/spidermonkeywasm2go/p108.Fn1536
func Fn1536(*base.Module, int32, int32, int32) int32

//go:linkname Fn2466 github.com/goccy/spidermonkeywasm2go/p83.Fn2466
func Fn2466(*base.Module, int32, int32, int32) int32

//go:linkname Fn2469 github.com/goccy/spidermonkeywasm2go/p62.Fn2469
func Fn2469(*base.Module, int32, int32, int32)

//go:linkname Fn2497 github.com/goccy/spidermonkeywasm2go/p86.Fn2497
func Fn2497(*base.Module, int32, int32, int32) int32

//go:linkname Fn2521 github.com/goccy/spidermonkeywasm2go/p88.Fn2521
func Fn2521(*base.Module, int32)

//go:linkname Fn2526 github.com/goccy/spidermonkeywasm2go/p109.Fn2526
func Fn2526(*base.Module, int32, int32)

//go:linkname Fn2534 github.com/goccy/spidermonkeywasm2go/p84.Fn2534
func Fn2534(*base.Module, int32)

//go:linkname Fn2560 github.com/goccy/spidermonkeywasm2go/p93.Fn2560
func Fn2560(*base.Module, int32, int32)

//go:linkname Fn2608 github.com/goccy/spidermonkeywasm2go/p104.Fn2608
func Fn2608(*base.Module, int32, int32) int32

//go:linkname Fn2611 github.com/goccy/spidermonkeywasm2go/p103.Fn2611
func Fn2611(*base.Module, int32, int32) int32

//go:linkname Fn2612 github.com/goccy/spidermonkeywasm2go/p124.Fn2612
func Fn2612(*base.Module, int32, int32) int32

//go:linkname Fn2954 github.com/goccy/spidermonkeywasm2go/p100.Fn2954
func Fn2954(*base.Module, int32, int32) int32

//go:linkname Fn3395 github.com/goccy/spidermonkeywasm2go/p117.Fn3395
func Fn3395(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3396 github.com/goccy/spidermonkeywasm2go/p94.Fn3396
func Fn3396(*base.Module, int32, int32) int32

//go:linkname Fn3441 github.com/goccy/spidermonkeywasm2go/p95.Fn3441
func Fn3441(*base.Module, int32, int32)

//go:linkname Fn3442 github.com/goccy/spidermonkeywasm2go/p27.Fn3442
func Fn3442(*base.Module, int32, int32, int32)

//go:linkname Fn3478 github.com/goccy/spidermonkeywasm2go/p103.Fn3478
func Fn3478(*base.Module, int32, int32, int32) int32

//go:linkname Fn3483 github.com/goccy/spidermonkeywasm2go/p122.Fn3483
func Fn3483(*base.Module, int32, int32)

//go:linkname Fn3508 github.com/goccy/spidermonkeywasm2go/p60.Fn3508
func Fn3508(*base.Module, int32, int32, int32)

//go:linkname Fn3680 github.com/goccy/spidermonkeywasm2go/p109.Fn3680
func Fn3680(*base.Module, int32) int32

//go:linkname Fn3718 github.com/goccy/spidermonkeywasm2go/p120.Fn3718
func Fn3718(*base.Module, int32, int32) int32

//go:linkname Fn3719 github.com/goccy/spidermonkeywasm2go/p129.Fn3719
func Fn3719(*base.Module, int32) int32

//go:linkname Fn3720 github.com/goccy/spidermonkeywasm2go/p129.Fn3720
func Fn3720(*base.Module, int32, int32, int32)

//go:linkname Fn3729 github.com/goccy/spidermonkeywasm2go/p118.Fn3729
func Fn3729(*base.Module, int32, int32)

//go:linkname Fn3730 github.com/goccy/spidermonkeywasm2go/p121.Fn3730
func Fn3730(*base.Module, int32, int32)

//go:linkname Fn3731 github.com/goccy/spidermonkeywasm2go/p111.Fn3731
func Fn3731(*base.Module, int32)

//go:linkname Fn3763 github.com/goccy/spidermonkeywasm2go/p118.Fn3763
func Fn3763(*base.Module, int32, int32, int32)

//go:linkname Fn3768 github.com/goccy/spidermonkeywasm2go/p104.Fn3768
func Fn3768(*base.Module, int32, int32) int32

//go:linkname Fn3776 github.com/goccy/spidermonkeywasm2go/p103.Fn3776
func Fn3776(*base.Module, int32)

//go:linkname Fn3843 github.com/goccy/spidermonkeywasm2go/p93.Fn3843
func Fn3843(*base.Module, int32)

//go:linkname Fn3845 github.com/goccy/spidermonkeywasm2go/p86.Fn3845
func Fn3845(*base.Module, int32)

//go:linkname Fn3870 github.com/goccy/spidermonkeywasm2go/p127.Fn3870
func Fn3870(*base.Module, int32) int32

//go:linkname Fn4908 github.com/goccy/spidermonkeywasm2go/p114.Fn4908
func Fn4908(*base.Module, int32, int32, int32) int32

//go:linkname Fn4920 github.com/goccy/spidermonkeywasm2go/p74.Fn4920
func Fn4920(*base.Module, int32, int32)

//go:linkname Fn4934 github.com/goccy/spidermonkeywasm2go/p120.Fn4934
func Fn4934(*base.Module, int32)

//go:linkname Fn4992 github.com/goccy/spidermonkeywasm2go/p100.Fn4992
func Fn4992(*base.Module, int32, int32, int32)

//go:linkname Fn5350 github.com/goccy/spidermonkeywasm2go/p114.Fn5350
func Fn5350(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5445 github.com/goccy/spidermonkeywasm2go/p128.Fn5445
func Fn5445(*base.Module, int32, int32, int32)

//go:linkname Fn5499 github.com/goccy/spidermonkeywasm2go/p93.Fn5499
func Fn5499(*base.Module, int32, int32)

//go:linkname Fn5621 github.com/goccy/spidermonkeywasm2go/p99.Fn5621
func Fn5621(*base.Module, int32, int32)

//go:linkname Fn6503 github.com/goccy/spidermonkeywasm2go/p56.Fn6503
func Fn6503(*base.Module, int32, int32)

//go:linkname Fn6513 github.com/goccy/spidermonkeywasm2go/p108.Fn6513
func Fn6513(*base.Module, int32)

//go:linkname Fn6637 github.com/goccy/spidermonkeywasm2go/p106.Fn6637
func Fn6637(*base.Module, int32) int32

//go:linkname Fn6653 github.com/goccy/spidermonkeywasm2go/p66.Fn6653
func Fn6653(*base.Module, int32)

//go:linkname Fn6684 github.com/goccy/spidermonkeywasm2go/p116.Fn6684
func Fn6684(*base.Module, int32)

//go:linkname Fn7120 github.com/goccy/spidermonkeywasm2go/p93.Fn7120
func Fn7120(*base.Module, int32, int32, int32) int32

//go:linkname Fn7121 github.com/goccy/spidermonkeywasm2go/p84.Fn7121
func Fn7121(*base.Module, int32, int32)

//go:linkname Fn8438 github.com/goccy/spidermonkeywasm2go/p119.Fn8438
func Fn8438(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8440 github.com/goccy/spidermonkeywasm2go/p118.Fn8440
func Fn8440(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8475 github.com/goccy/spidermonkeywasm2go/p83.Fn8475
func Fn8475(*base.Module, int32) int32

//go:linkname Fn8478 github.com/goccy/spidermonkeywasm2go/p107.Fn8478
func Fn8478(*base.Module, int32, int32)

//go:linkname Fn8480 github.com/goccy/spidermonkeywasm2go/p124.Fn8480
func Fn8480(*base.Module, int32, int32, int32) int32

//go:linkname Fn8485 github.com/goccy/spidermonkeywasm2go/p99.Fn8485
func Fn8485(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8497 github.com/goccy/spidermonkeywasm2go/p53.Fn8497
func Fn8497(*base.Module, int32, int32, int32, int32)

//go:linkname Fn8509 github.com/goccy/spidermonkeywasm2go/p77.Fn8509
func Fn8509(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8512 github.com/goccy/spidermonkeywasm2go/p128.Fn8512
func Fn8512(*base.Module, int32) int32

//go:linkname Fn8514 github.com/goccy/spidermonkeywasm2go/p60.Fn8514
func Fn8514(*base.Module, int32, int32, int32)

//go:linkname Fn8515 github.com/goccy/spidermonkeywasm2go/p65.Fn8515
func Fn8515(*base.Module, int32, int32, int32)

//go:linkname Fn8586 github.com/goccy/spidermonkeywasm2go/p128.Fn8586
func Fn8586(*base.Module, int32)

//go:linkname Fn8591 github.com/goccy/spidermonkeywasm2go/p124.Fn8591
func Fn8591(*base.Module, int32)

//go:linkname Fn8593 github.com/goccy/spidermonkeywasm2go/p121.Fn8593
func Fn8593(*base.Module, int32, int32) int32

//go:linkname Fn8594 github.com/goccy/spidermonkeywasm2go/p105.Fn8594
func Fn8594(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn8607 github.com/goccy/spidermonkeywasm2go/p103.Fn8607
func Fn8607(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn8627 github.com/goccy/spidermonkeywasm2go/p94.Fn8627
func Fn8627(*base.Module, int32, int32, int32, int32)

//go:linkname Fn8629 github.com/goccy/spidermonkeywasm2go/p83.Fn8629
func Fn8629(*base.Module, int32, int32, int32, int32)

//go:linkname Fn8631 github.com/goccy/spidermonkeywasm2go/p56.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn8637 github.com/goccy/spidermonkeywasm2go/p87.Fn8637
func Fn8637(*base.Module, int32, int32) int32

//go:linkname Fn8640 github.com/goccy/spidermonkeywasm2go/p55.Fn8640
func Fn8640(*base.Module, int32, int32, int32, int32)

//go:linkname Fn8646 github.com/goccy/spidermonkeywasm2go/p34.Fn8646
func Fn8646(*base.Module) int32

//go:linkname Fn8651 github.com/goccy/spidermonkeywasm2go/p126.Fn8651
func Fn8651(*base.Module, int32, int32) int32

//go:linkname Fn8654 github.com/goccy/spidermonkeywasm2go/p110.Fn8654
func Fn8654(*base.Module, int32, int32) int32

//go:linkname Fn8663 github.com/goccy/spidermonkeywasm2go/p26.Fn8663
func Fn8663(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn8839 github.com/goccy/spidermonkeywasm2go/p115.Fn8839
func Fn8839(*base.Module, int32, int32, int32) int32

//go:linkname Fn8846 github.com/goccy/spidermonkeywasm2go/p83.Fn8846
func Fn8846(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8848 github.com/goccy/spidermonkeywasm2go/p69.Fn8848
func Fn8848(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8856 github.com/goccy/spidermonkeywasm2go/p117.Fn8856
func Fn8856(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8857 github.com/goccy/spidermonkeywasm2go/p106.Fn8857
func Fn8857(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8891 github.com/goccy/spidermonkeywasm2go/p103.Fn8891
func Fn8891(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8892 github.com/goccy/spidermonkeywasm2go/p114.Fn8892
func Fn8892(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8894 github.com/goccy/spidermonkeywasm2go/p126.Fn8894
func Fn8894(*base.Module, int32, int32, int32) int32

//go:linkname Fn8928 github.com/goccy/spidermonkeywasm2go/p127.Fn8928
func Fn8928(*base.Module, int32) int32

//go:linkname Fn8933 github.com/goccy/spidermonkeywasm2go/p123.Fn8933
func Fn8933(*base.Module, int32, int32, int32)

//go:linkname Fn8934 github.com/goccy/spidermonkeywasm2go/p117.Fn8934
func Fn8934(*base.Module, int32, int32, int32, int32)

//go:linkname Fn10871 github.com/goccy/spidermonkeywasm2go/p87.Fn10871
func Fn10871(*base.Module, int32)

//go:linkname Fn10872 github.com/goccy/spidermonkeywasm2go/p129.Fn10872
func Fn10872(*base.Module)

//go:linkname Fn10873 github.com/goccy/spidermonkeywasm2go/p44.Fn10873
func Fn10873(*base.Module, int32, int32) int32

//go:linkname Fn10874 github.com/goccy/spidermonkeywasm2go/p44.Fn10874
func Fn10874(*base.Module, int32, int32)

//go:linkname Fn10992 github.com/goccy/spidermonkeywasm2go/p97.Fn10992
func Fn10992(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11038 github.com/goccy/spidermonkeywasm2go/p129.Fn11038
func Fn11038(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11080 github.com/goccy/spidermonkeywasm2go/p123.Fn11080
func Fn11080(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11094 github.com/goccy/spidermonkeywasm2go/p126.Fn11094
func Fn11094(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11112 github.com/goccy/spidermonkeywasm2go/p113.Fn11112
func Fn11112(*base.Module, int32, int32) int32

//go:linkname Fn11123 github.com/goccy/spidermonkeywasm2go/p122.Fn11123
func Fn11123(*base.Module, int32, int32, int32) int32
