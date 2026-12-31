package main

import "fmt"

// 打印左上直角三角形
func LeftTriangle() {
	lines := 8
	for i := 0; i <= lines; i++ {
		for j := 8; j >= i; j-- {
			fmt.Print("* ")
		}
		fmt.Println()
	}
}

// 打印所有水仙花数（三位数，其各位数字的立方之和等于该数）
func flowernumber() {
	var a, b, c int
	for i := 100; i < 1000; i++ {
		a = i / 100
		b = i / 10 % 10
		c = i % 10
		if a*a*a+b*b*b+c*c*c == i {
			fmt.Println(i)
		}
	}

}

/*
第 2 章综合练习：校园停车场日结

依次读取停车时长，单位为整数分钟。输入 0 时结束，当天最多处理 5 辆有效车辆。
负数和超过 1440 的时长无效。遇到无效输入，提示错误并继续，不占车辆名额。

每辆车的收费规则如下。
1. 前 30 分钟免费。
2. 超出部分按小时收费，不满一小时按一小时计。
3. 第 1、2 个计费小时各收 3 元，之后每个计费小时收 2 元，单车最高 16 元。

逐辆打印有效车辆序号和收费。结束时输出有效车辆数、免费车辆数和总收入。
本题要求使用循环、条件判断和 switch，不需要预先保存所有输入。

样例输入：-5 30 31 90 151 600 0
预期收费：0、3、3、8、16 元。共 5 辆，免费 1 辆，总收入 30 元。
再试试：第一个数就是 0；先输入 1441 再输入 1440；恰好停 150 分钟。
*/

func inputTime() {
	fmt.Println("请输入停车时长（分钟），输入 0 结束：")
	var count int = 0
	var totalIncome int
	var freeCount int

	for {
		var time int
		fmt.Scan(&time)
		if time == 0 {
			break
		} else if time < 0 || time > 1440 {
			fmt.Println("输入无效，请重新输入。")
			continue
		}
		if time <= 30 {
			fmt.Printf("第%d辆车收费:0 元\n", count+1)
			freeCount++
		} else {
			hours := (time - 30 + 59) / 60 // 向上取整计算小时数
			var fee int
			switch {
			case hours == 1:
				fee = 3
			case hours == 2:
				fee = 6
			case hours >= 3:
				fee = 6 + (hours-2)*2
				if fee > 16 {
					fee = 16
				}
			}
			fmt.Printf("第%d辆车收费:%d 元\n", count+1, fee)
			totalIncome += fee
		}

		count++
		if count >= 5 {
			fmt.Println("当天已处理 5 辆有效车辆，无法继续处理。")
			break
		}

	}
	fmt.Printf("有效车辆数：%d 辆，免费车辆数：%d 辆，总收入：%d 元。\n", count, freeCount, totalIncome)
}
