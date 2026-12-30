package main

import "fmt"

/*
第 1 章综合练习：打印店结算小票

学校打印店按分计价。黑白每页 18 分，彩色每页 85 分，每份装订费 250 分。
一笔订单包含若干份相同的讲义。每份有黑白页和彩色页，全部装订。
会员且订单原价满 20 元时减 3 元，其他情况不优惠。

请用常量表示固定价格和优惠规则，用变量表示订单信息。
输出顾客姓名、份数、总页数、是否享受优惠、原价、实付金额和平均每份实付金额。
金额以元为单位，保留两位小数。平均金额只在显示时取两位小数。
本题只考虑正整数份数和非负整数页数。

样例：patrick，会员，3 份，每份黑白 20 页、彩色 4 页。
预期：共 72 页，享受优惠，原价 28.50 元，实付 25.50 元，平均每份 8.50 元。

再试试：相同订单换成非会员；会员只印 1 份，每份黑白 50 页、彩色 10 页。
*/

const (
	blackWhitePrice = 0.18
	colorPrice      = 0.85
	fixedPrice      = 2.50
	vipthreshold    = 20.00
	vipdiscount     = 3.00
)

func price(
	isVip bool,
	blackWhitePages int,
	colorPages int,
	copies int,
	name string,
) {

	originalPrice := float64(blackWhitePages)*blackWhitePrice*float64(copies) +
		float64(colorPages)*colorPrice*float64(copies) +
		fixedPrice*float64(copies)

	totalPages := (blackWhitePages + colorPages) * copies

	var isVipDiscount bool
	var finalPrice float64
	var averagePrice float64

	if isVip && originalPrice >= vipthreshold {
		isVipDiscount = true
		finalPrice = originalPrice - vipdiscount
	} else {
		isVipDiscount = false
		finalPrice = originalPrice
	}
	averagePrice = finalPrice / float64(copies)

	fmt.Printf("顾客姓名：%s\n", name)
	fmt.Printf("份数：%d\n", copies)
	fmt.Printf("总页数：%d\n", totalPages)
	fmt.Printf("是否享受优惠：%t\n", isVipDiscount)
	fmt.Printf("原价：%.2f 元\n", originalPrice)
	fmt.Printf("实付金额：%.2f 元\n", finalPrice)
	fmt.Printf("平均每份实付金额：%.2f 元\n", averagePrice)

}
