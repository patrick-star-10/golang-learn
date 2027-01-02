package main

import (
	"fmt"
)

/*
第 4 章综合练习：图书馆借阅榜

图书馆有 3 个阅览室，每个阅览室按时间先后记录当天借出的书名。
请用一个固定长度的数组保存 3 个阅览室各自的借阅记录。每个阅览室的记录数量不限。

1. 按阅览室编号从小到大、室内记录从早到晚合并记录，忽略空书名。
2. 用 map 统计每本书的借阅次数，并输出按首次出现顺序排列的去重书单。
3. 输出借阅次数最多的所有书名。并列时保持首次出现顺序。
4. 保存合并记录的独立副本，再撤销最后一条有效借阅。重新输出榜单，
   原始阅览室记录和撤销前的副本都不能改变。

样例：一室 [Go, SQL, Go]，二室 [SQL, Linux]，三室 [空书名, Linux]。
预期：撤销前 Go、SQL、Linux 各 2 次，三者并列第一。
撤销后 Go、SQL 各 2 次，并列第一，Linux 为 1 次。副本仍有 6 条有效记录。
再试试：三个阅览室都没有有效记录时，输出“暂无借阅”，撤销操作不能报错。
*/

var books = [3][]string{
	{"Go", "SQL", "Go"},
	{"SQL", "Linux"},
	{"", "Linux"},
}

// 统计借阅次数
func countBooks(merged []string) (int, map[string]int) {
	var bookCounts = make(map[string]int)
	num := 0
	for _, book := range merged {
		if book != "" {
			bookCounts[book]++
			num++
		}
	}
	return num, bookCounts
}

// 合并借阅记录
func intergrateBooks() []string {
	var merged []string
	nums := 0
	for _, room := range books {
		for _, book := range room {
			if book != "" {
				merged = append(merged, book)
				nums++
			}
		}
	}
	fmt.Printf("合并后的借阅记录：%v\n", merged)
	fmt.Printf("借阅总数：%d\n", nums)
	return merged
}

// 去重书单
func uniqueBooks(merged []string) []string {
	seen := make(map[string]struct{}, len(merged))
	res := make([]string, 0, len(seen))
	for _, book := range merged {
		if _, ok := seen[book]; ok {
			continue
		} else {
			seen[book] = struct{}{}
			res = append(res, book)
		}

	}
	fmt.Printf("去重后的书单：%v\n", res)
	return res
}

// 统计借阅次数最多的书籍
func maxBorrowedBooks(bookCounts map[string]int, res []string) []string {
	maxCount := 0
	for _, count := range bookCounts {
		if count > maxCount {
			maxCount = count
		}
	}
	var result []string
	for _, book := range res {
		if bookCounts[book] == maxCount {
			result = append(result, book)
		}
	}
	fmt.Printf("借阅次数最多的书籍：%v\n", result)
	return result
}

func sum() {
	merge := intergrateBooks()
	_, bookCounts := countBooks(merge)
	res := uniqueBooks(merge)
	maxBorrowedBooks(bookCounts, res)
}
