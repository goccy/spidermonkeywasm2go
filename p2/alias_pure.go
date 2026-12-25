//go:build !arm64 && !amd64

package p2

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "unsafe"
)

//go:linkname Fn315 github.com/goccy/spidermonkeywasm2go/p129.Fn315
func Fn315(*base.Module, int32, int32, int32, int32)

//go:linkname Fn943 github.com/goccy/spidermonkeywasm2go/p129.Fn943
func Fn943(*base.Module, int32)

//go:linkname Fn1062 github.com/goccy/spidermonkeywasm2go/p75.Fn1062
func Fn1062(*base.Module, int32)

//go:linkname Fn1104 github.com/goccy/spidermonkeywasm2go/p113.Fn1104
func Fn1104(*base.Module, int32, int32) int32

//go:linkname Fn1105 github.com/goccy/spidermonkeywasm2go/p110.Fn1105
func Fn1105(*base.Module, int32, int32) int32

//go:linkname Fn1106 github.com/goccy/spidermonkeywasm2go/p106.Fn1106
func Fn1106(*base.Module, int32, int32) int32

//go:linkname Fn1126 github.com/goccy/spidermonkeywasm2go/p89.Fn1126
func Fn1126(*base.Module, int32, int32) int32

//go:linkname Fn1158 github.com/goccy/spidermonkeywasm2go/p124.Fn1158
func Fn1158(*base.Module, int32, int32) int32

//go:linkname Fn1181 github.com/goccy/spidermonkeywasm2go/p94.Fn1181
func Fn1181(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1187 github.com/goccy/spidermonkeywasm2go/p116.Fn1187
func Fn1187(*base.Module, int32, int32) int32

//go:linkname Fn1206 github.com/goccy/spidermonkeywasm2go/p121.Fn1206
func Fn1206(*base.Module, int32, int32, int32)

//go:linkname Fn1579 github.com/goccy/spidermonkeywasm2go/p86.Fn1579
func Fn1579(*base.Module, float64, float64) float64

//go:linkname Fn1632 github.com/goccy/spidermonkeywasm2go/p111.Fn1632
func Fn1632(*base.Module, int32) int32

//go:linkname Fn1633 github.com/goccy/spidermonkeywasm2go/p95.Fn1633
func Fn1633(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1660 github.com/goccy/spidermonkeywasm2go/p111.Fn1660
func Fn1660(*base.Module, int32) int32

//go:linkname Fn1773 github.com/goccy/spidermonkeywasm2go/p129.Fn1773
func Fn1773(*base.Module, int32, int32) int32

//go:linkname Fn1801 github.com/goccy/spidermonkeywasm2go/p107.Fn1801
func Fn1801(*base.Module, int32, int32) float64

//go:linkname Fn1803 github.com/goccy/spidermonkeywasm2go/p105.Fn1803
func Fn1803(*base.Module, int32, int32) float64

//go:linkname Fn1822 github.com/goccy/spidermonkeywasm2go/p113.Fn1822
func Fn1822(*base.Module, int32, int32) int32

//go:linkname Fn3242 github.com/goccy/spidermonkeywasm2go/p82.Fn3242
func Fn3242(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3388 github.com/goccy/spidermonkeywasm2go/p125.Fn3388
func Fn3388(*base.Module, int32, int32)

//go:linkname Fn3508 github.com/goccy/spidermonkeywasm2go/p60.Fn3508
func Fn3508(*base.Module, int32, int32, int32)

//go:linkname Fn4701 github.com/goccy/spidermonkeywasm2go/p129.Fn4701
func Fn4701(*base.Module, int32, int32, int32)

//go:linkname Fn4706 github.com/goccy/spidermonkeywasm2go/p120.Fn4706
func Fn4706(*base.Module, int32, int32)

//go:linkname Fn4707 github.com/goccy/spidermonkeywasm2go/p109.Fn4707
func Fn4707(*base.Module, int32, int64, int32)

//go:linkname Fn4709 github.com/goccy/spidermonkeywasm2go/p120.Fn4709
func Fn4709(*base.Module, int32, int32)

//go:linkname Fn4731 github.com/goccy/spidermonkeywasm2go/p105.Fn4731
func Fn4731(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4733 github.com/goccy/spidermonkeywasm2go/p129.Fn4733
func Fn4733(*base.Module, int32, int32, int32)

//go:linkname Fn4744 github.com/goccy/spidermonkeywasm2go/p125.Fn4744
func Fn4744(*base.Module, int32, int64, int32) int32

//go:linkname Fn4745 github.com/goccy/spidermonkeywasm2go/p129.Fn4745
func Fn4745(*base.Module, int32, int32)

//go:linkname Fn4749 github.com/goccy/spidermonkeywasm2go/p129.Fn4749
func Fn4749(*base.Module, int32, int32) int32

//go:linkname Fn4759 github.com/goccy/spidermonkeywasm2go/p129.Fn4759
func Fn4759(*base.Module, int32, int32, int32) int32

//go:linkname Fn4770 github.com/goccy/spidermonkeywasm2go/p124.Fn4770
func Fn4770(*base.Module, int32, int32, int32) int32

//go:linkname Fn4772 github.com/goccy/spidermonkeywasm2go/p129.Fn4772
func Fn4772(*base.Module, int32, int32) int32

//go:linkname Fn4773 github.com/goccy/spidermonkeywasm2go/p129.Fn4773
func Fn4773(*base.Module, int32, int32) int32

//go:linkname Fn4775 github.com/goccy/spidermonkeywasm2go/p81.Fn4775
func Fn4775(*base.Module, int32) int32

//go:linkname Fn4776 github.com/goccy/spidermonkeywasm2go/p86.Fn4776
func Fn4776(*base.Module, int32) int32

//go:linkname Fn4777 github.com/goccy/spidermonkeywasm2go/p86.Fn4777
func Fn4777(*base.Module, int32, int32) int32

//go:linkname Fn4778 github.com/goccy/spidermonkeywasm2go/p81.Fn4778
func Fn4778(*base.Module, int32, int32) int32

//go:linkname Fn4779 github.com/goccy/spidermonkeywasm2go/p82.Fn4779
func Fn4779(*base.Module, int32, int32) int32

//go:linkname Fn4780 github.com/goccy/spidermonkeywasm2go/p97.Fn4780
func Fn4780(*base.Module, int32, int32) int32

//go:linkname Fn4781 github.com/goccy/spidermonkeywasm2go/p107.Fn4781
func Fn4781(*base.Module, int32, int32) int32

//go:linkname Fn4782 github.com/goccy/spidermonkeywasm2go/p99.Fn4782
func Fn4782(*base.Module, int32, int32) int32

//go:linkname Fn4783 github.com/goccy/spidermonkeywasm2go/p72.Fn4783
func Fn4783(*base.Module, int32, int32) int32

//go:linkname Fn4784 github.com/goccy/spidermonkeywasm2go/p104.Fn4784
func Fn4784(*base.Module, int32, int32) int32

//go:linkname Fn4785 github.com/goccy/spidermonkeywasm2go/p74.Fn4785
func Fn4785(*base.Module, int32, int32) int32

//go:linkname Fn4786 github.com/goccy/spidermonkeywasm2go/p105.Fn4786
func Fn4786(*base.Module, int32, int32) int32

//go:linkname Fn4787 github.com/goccy/spidermonkeywasm2go/p95.Fn4787
func Fn4787(*base.Module, int32, int32)

//go:linkname Fn4788 github.com/goccy/spidermonkeywasm2go/p100.Fn4788
func Fn4788(*base.Module, int32, int32)

//go:linkname Fn4789 github.com/goccy/spidermonkeywasm2go/p74.Fn4789
func Fn4789(*base.Module, int32, int32) int32

//go:linkname Fn4790 github.com/goccy/spidermonkeywasm2go/p83.Fn4790
func Fn4790(*base.Module, int32, int32) int32

//go:linkname Fn4791 github.com/goccy/spidermonkeywasm2go/p113.Fn4791
func Fn4791(*base.Module, int32, int32) int32

//go:linkname Fn4792 github.com/goccy/spidermonkeywasm2go/p100.Fn4792
func Fn4792(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4793 github.com/goccy/spidermonkeywasm2go/p104.Fn4793
func Fn4793(*base.Module, int32, int32) int32

//go:linkname Fn4794 github.com/goccy/spidermonkeywasm2go/p129.Fn4794
func Fn4794(*base.Module, int32, int32) int32

//go:linkname Fn4797 github.com/goccy/spidermonkeywasm2go/p125.Fn4797
func Fn4797(*base.Module, int32, int32, int32)

//go:linkname Fn4798 github.com/goccy/spidermonkeywasm2go/p129.Fn4798
func Fn4798(*base.Module, int32, int32) int32

//go:linkname Fn4804 github.com/goccy/spidermonkeywasm2go/p129.Fn4804
func Fn4804(*base.Module, int32, int32)

//go:linkname Fn4807 github.com/goccy/spidermonkeywasm2go/p75.Fn4807
func Fn4807(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4818 github.com/goccy/spidermonkeywasm2go/p129.Fn4818
func Fn4818(*base.Module, int32) int32

//go:linkname Fn4819 github.com/goccy/spidermonkeywasm2go/p129.Fn4819
func Fn4819(*base.Module, int32, int32) int32

//go:linkname Fn4820 github.com/goccy/spidermonkeywasm2go/p127.Fn4820
func Fn4820(*base.Module, int32, int64) int32

//go:linkname Fn4823 github.com/goccy/spidermonkeywasm2go/p77.Fn4823
func Fn4823(*base.Module, int32) int32

//go:linkname Fn4824 github.com/goccy/spidermonkeywasm2go/p122.Fn4824
func Fn4824(*base.Module, int32, int32) int32

//go:linkname Fn4829 github.com/goccy/spidermonkeywasm2go/p125.Fn4829
func Fn4829(*base.Module, int32, int32, int32) int32

//go:linkname Fn4830 github.com/goccy/spidermonkeywasm2go/p116.Fn4830
func Fn4830(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4832 github.com/goccy/spidermonkeywasm2go/p105.Fn4832
func Fn4832(*base.Module, int32, int32) int32

//go:linkname Fn4833 github.com/goccy/spidermonkeywasm2go/p112.Fn4833
func Fn4833(*base.Module, int32, int32, int32) int32

//go:linkname Fn4842 github.com/goccy/spidermonkeywasm2go/p129.Fn4842
func Fn4842(*base.Module, int32, int32)

//go:linkname Fn4844 github.com/goccy/spidermonkeywasm2go/p123.Fn4844
func Fn4844(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4847 github.com/goccy/spidermonkeywasm2go/p78.Fn4847
func Fn4847(*base.Module, int32, int32, int32) int32

//go:linkname Fn4854 github.com/goccy/spidermonkeywasm2go/p108.Fn4854
func Fn4854(*base.Module, int32) int32

//go:linkname Fn4855 github.com/goccy/spidermonkeywasm2go/p109.Fn4855
func Fn4855(*base.Module, int32, int32)

//go:linkname Fn4863 github.com/goccy/spidermonkeywasm2go/p129.Fn4863
func Fn4863(*base.Module, int32, int32, int32)

//go:linkname Fn4864 github.com/goccy/spidermonkeywasm2go/p129.Fn4864
func Fn4864(*base.Module, int32, int32, int32)

//go:linkname Fn4865 github.com/goccy/spidermonkeywasm2go/p129.Fn4865
func Fn4865(*base.Module, int32, int32, int32)

//go:linkname Fn4866 github.com/goccy/spidermonkeywasm2go/p129.Fn4866
func Fn4866(*base.Module, int32, int32) int32

//go:linkname Fn4867 github.com/goccy/spidermonkeywasm2go/p129.Fn4867
func Fn4867(*base.Module, int32, int32) int32

//go:linkname Fn5134 github.com/goccy/spidermonkeywasm2go/p106.Fn5134
func Fn5134(*base.Module, int32) int32

//go:linkname Fn5317 github.com/goccy/spidermonkeywasm2go/p127.Fn5317
func Fn5317(*base.Module, int32) int32

//go:linkname Fn5319 github.com/goccy/spidermonkeywasm2go/p127.Fn5319
func Fn5319(*base.Module, int32) int32

//go:linkname Fn5320 github.com/goccy/spidermonkeywasm2go/p125.Fn5320
func Fn5320(*base.Module, int32, int32)

//go:linkname Fn5402 github.com/goccy/spidermonkeywasm2go/p94.Fn5402
func Fn5402(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5435 github.com/goccy/spidermonkeywasm2go/p118.Fn5435
func Fn5435(*base.Module, int32, int32) int32

//go:linkname Fn5496 github.com/goccy/spidermonkeywasm2go/p124.Fn5496
func Fn5496(*base.Module, int32)

//go:linkname Fn5501 github.com/goccy/spidermonkeywasm2go/p37.Fn5501
func Fn5501(*base.Module, int32, int32, int32)

//go:linkname Fn5688 github.com/goccy/spidermonkeywasm2go/p120.Fn5688
func Fn5688(*base.Module, int32, int32, int32)

//go:linkname Fn5881 github.com/goccy/spidermonkeywasm2go/p67.Fn5881
func Fn5881(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5896 github.com/goccy/spidermonkeywasm2go/p116.Fn5896
func Fn5896(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5903 github.com/goccy/spidermonkeywasm2go/p93.Fn5903
func Fn5903(*base.Module, int32, int32)

//go:linkname Fn5955 github.com/goccy/spidermonkeywasm2go/p29.Fn5955
func Fn5955(*base.Module, int32, int32) int32

//go:linkname Fn6081 github.com/goccy/spidermonkeywasm2go/p119.Fn6081
func Fn6081(*base.Module, int32, int32, int32) int32

//go:linkname Fn6082 github.com/goccy/spidermonkeywasm2go/p119.Fn6082
func Fn6082(*base.Module, int32, int32, int32) int32

//go:linkname Fn6083 github.com/goccy/spidermonkeywasm2go/p119.Fn6083
func Fn6083(*base.Module, int32, int32, int32) int32

//go:linkname Fn6084 github.com/goccy/spidermonkeywasm2go/p119.Fn6084
func Fn6084(*base.Module, int32, int32, int32) int32

//go:linkname Fn6085 github.com/goccy/spidermonkeywasm2go/p119.Fn6085
func Fn6085(*base.Module, int32, int32, int32) int32

//go:linkname Fn6086 github.com/goccy/spidermonkeywasm2go/p119.Fn6086
func Fn6086(*base.Module, int32, int32, int32) int32

//go:linkname Fn6087 github.com/goccy/spidermonkeywasm2go/p119.Fn6087
func Fn6087(*base.Module, int32, int32, int32) int32

//go:linkname Fn6088 github.com/goccy/spidermonkeywasm2go/p119.Fn6088
func Fn6088(*base.Module, int32, int32, int32) int32

//go:linkname Fn6089 github.com/goccy/spidermonkeywasm2go/p119.Fn6089
func Fn6089(*base.Module, int32, int32, int32) int32

//go:linkname Fn6090 github.com/goccy/spidermonkeywasm2go/p119.Fn6090
func Fn6090(*base.Module, int32, int32, int32) int32

//go:linkname Fn6091 github.com/goccy/spidermonkeywasm2go/p119.Fn6091
func Fn6091(*base.Module, int32, int32, int32) int32

//go:linkname Fn6092 github.com/goccy/spidermonkeywasm2go/p119.Fn6092
func Fn6092(*base.Module, int32, int32, int32) int32

//go:linkname Fn6093 github.com/goccy/spidermonkeywasm2go/p119.Fn6093
func Fn6093(*base.Module, int32, int32) int32

//go:linkname Fn6094 github.com/goccy/spidermonkeywasm2go/p120.Fn6094
func Fn6094(*base.Module, int32, int32) int32

//go:linkname Fn6095 github.com/goccy/spidermonkeywasm2go/p119.Fn6095
func Fn6095(*base.Module, int32, int32) int32

//go:linkname Fn6096 github.com/goccy/spidermonkeywasm2go/p120.Fn6096
func Fn6096(*base.Module, int32, int32) int32

//go:linkname Fn6097 github.com/goccy/spidermonkeywasm2go/p119.Fn6097
func Fn6097(*base.Module, int32, int32) int32

//go:linkname Fn6098 github.com/goccy/spidermonkeywasm2go/p120.Fn6098
func Fn6098(*base.Module, int32, int32) int32

//go:linkname Fn6099 github.com/goccy/spidermonkeywasm2go/p119.Fn6099
func Fn6099(*base.Module, int32, int32) int32

//go:linkname Fn6100 github.com/goccy/spidermonkeywasm2go/p120.Fn6100
func Fn6100(*base.Module, int32, int32) int32

//go:linkname Fn6101 github.com/goccy/spidermonkeywasm2go/p119.Fn6101
func Fn6101(*base.Module, int32, int32) int32

//go:linkname Fn6102 github.com/goccy/spidermonkeywasm2go/p120.Fn6102
func Fn6102(*base.Module, int32, int32) int32

//go:linkname Fn6103 github.com/goccy/spidermonkeywasm2go/p119.Fn6103
func Fn6103(*base.Module, int32, int32) int32

//go:linkname Fn6104 github.com/goccy/spidermonkeywasm2go/p120.Fn6104
func Fn6104(*base.Module, int32, int32) int32

//go:linkname Fn6105 github.com/goccy/spidermonkeywasm2go/p119.Fn6105
func Fn6105(*base.Module, int32, int32) int32

//go:linkname Fn6106 github.com/goccy/spidermonkeywasm2go/p120.Fn6106
func Fn6106(*base.Module, int32, int32) int32

//go:linkname Fn6107 github.com/goccy/spidermonkeywasm2go/p119.Fn6107
func Fn6107(*base.Module, int32, int32) int32

//go:linkname Fn6108 github.com/goccy/spidermonkeywasm2go/p120.Fn6108
func Fn6108(*base.Module, int32, int32) int32

//go:linkname Fn6109 github.com/goccy/spidermonkeywasm2go/p119.Fn6109
func Fn6109(*base.Module, int32, int32) int32

//go:linkname Fn6110 github.com/goccy/spidermonkeywasm2go/p120.Fn6110
func Fn6110(*base.Module, int32, int32) int32

//go:linkname Fn6111 github.com/goccy/spidermonkeywasm2go/p119.Fn6111
func Fn6111(*base.Module, int32, int32) int32

//go:linkname Fn6112 github.com/goccy/spidermonkeywasm2go/p120.Fn6112
func Fn6112(*base.Module, int32, int32) int32

//go:linkname Fn6113 github.com/goccy/spidermonkeywasm2go/p119.Fn6113
func Fn6113(*base.Module, int32, int32) int32

//go:linkname Fn6114 github.com/goccy/spidermonkeywasm2go/p120.Fn6114
func Fn6114(*base.Module, int32, int32) int32

//go:linkname Fn6115 github.com/goccy/spidermonkeywasm2go/p119.Fn6115
func Fn6115(*base.Module, int32, int32) int32

//go:linkname Fn6116 github.com/goccy/spidermonkeywasm2go/p120.Fn6116
func Fn6116(*base.Module, int32, int32) int32

//go:linkname Fn6632 github.com/goccy/spidermonkeywasm2go/p77.Fn6632
func Fn6632(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6687 github.com/goccy/spidermonkeywasm2go/p125.Fn6687
func Fn6687(*base.Module, int32)

//go:linkname Fn6691 github.com/goccy/spidermonkeywasm2go/p128.Fn6691
func Fn6691(*base.Module, int32)

//go:linkname Fn6694 github.com/goccy/spidermonkeywasm2go/p107.Fn6694
func Fn6694(*base.Module, int32, int32, int32) int32

//go:linkname Fn6696 github.com/goccy/spidermonkeywasm2go/p110.Fn6696
func Fn6696(*base.Module, int32, int32, int32) int32

//go:linkname Fn6698 github.com/goccy/spidermonkeywasm2go/p110.Fn6698
func Fn6698(*base.Module, int32, int32, int32) int32

//go:linkname Fn6720 github.com/goccy/spidermonkeywasm2go/p40.Fn6720
func Fn6720(*base.Module, int32, int32, int32) int32

//go:linkname Fn6721 github.com/goccy/spidermonkeywasm2go/p36.Fn6721
func Fn6721(*base.Module, int32, int32, int32) int32

//go:linkname Fn6760 github.com/goccy/spidermonkeywasm2go/p53.Fn6760
func Fn6760(*base.Module, int32, int32) int32

//go:linkname Fn6851 github.com/goccy/spidermonkeywasm2go/p104.Fn6851
func Fn6851(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6986 github.com/goccy/spidermonkeywasm2go/p104.Fn6986
func Fn6986(*base.Module, int32, int32, int32)

//go:linkname Fn10873 github.com/goccy/spidermonkeywasm2go/p44.Fn10873
func Fn10873(*base.Module, int32, int32) int32

//go:linkname Fn11088 github.com/goccy/spidermonkeywasm2go/p124.Fn11088
func Fn11088(*base.Module, int32, int32, int32) int32

//go:linkname Fn11169 github.com/goccy/spidermonkeywasm2go/p125.Fn11169
func Fn11169(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn11171 github.com/goccy/spidermonkeywasm2go/p123.Fn11171
func Fn11171(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11172 github.com/goccy/spidermonkeywasm2go/p123.Fn11172
func Fn11172(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11174 github.com/goccy/spidermonkeywasm2go/p125.Fn11174
func Fn11174(*base.Module, int32, int32, int32) int32

//go:linkname Fn11176 github.com/goccy/spidermonkeywasm2go/p125.Fn11176
func Fn11176(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn11177 github.com/goccy/spidermonkeywasm2go/p125.Fn11177
func Fn11177(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11178 github.com/goccy/spidermonkeywasm2go/p125.Fn11178
func Fn11178(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11179 github.com/goccy/spidermonkeywasm2go/p125.Fn11179
func Fn11179(*base.Module, int32, int32) int32

//go:linkname Fn11180 github.com/goccy/spidermonkeywasm2go/p125.Fn11180
func Fn11180(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn11181 github.com/goccy/spidermonkeywasm2go/p122.Fn11181
func Fn11181(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn11190 github.com/goccy/spidermonkeywasm2go/p123.Fn11190
func Fn11190(*base.Module, int32, int32, int64, int32, int32, int64, int32)
