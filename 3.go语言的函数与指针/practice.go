package main

import "fmt"

/*
第 3 章综合练习：社团经费账本

社团有一笔整数元经费。正数表示收入，负数表示支出，0 表示无效记录。
余额不足时拒绝该笔支出，后面的记录仍要继续处理。余额允许恰好归零。

 1. 编写一个函数，通过指针修改外部余额，返回本次交易是否成功。
 2. 编写一个支持可变参数的批量记账函数，按顺序处理交易，返回成功笔数、
    拒绝笔数和本批净变动额。没有交易时，三个返回值均为 0。
 3. 用闭包提供独立的流水号。每个社团从 1 开始，只有成功交易才占用号码。
    同一社团分批记账，余额和流水号都要延续。禁止使用全局变量。

样例：初始余额 100，第一批交易为 -30、-80、50、0、-120。
预期：成功 3 笔，拒绝 2 笔，净变动 -100，余额 0，成功流水号为 1、2、3。
第二批收入 20 元，流水号应为 4。另一个社团的第一笔成功交易仍为 1。
*/

func charge(amount int, balance *int) bool {
	if amount == 0 {
		return false
	} else if amount < 0 && *balance+amount < 0 {
		return false
	} else {
		*balance += amount
		return true
	}
}

func batchCharge(balance *int, ST func() int, transactions ...int) (successCount int, rejectCount int, netChange int) {
	for _, mount := range transactions {
		if charge(mount, balance) {
			successCount++
			netChange += mount
		} else {
			rejectCount++
		}
	}
	fmt.Printf("成功 %d 笔，拒绝 %d 笔，净变动 %d，余额 %d\n", successCount, rejectCount, netChange, *balance)
	fmt.Printf("成功流水号为：")
	for i := 1; i <= successCount; i++ {
		fmt.Printf("%d ", ST())
	}
	fmt.Println()
	return successCount, rejectCount, netChange
}

func streamNum() func() int {
	var num int = 0
	return func() int {
		num++
		return num
	}
}

func Main() {
	var balance int = 100
	ST := streamNum()
	batchCharge(&balance, ST, -30, -80, 50, 0, -120)
}
