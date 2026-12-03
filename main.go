package main

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

const fenPerYuan = 100

// maxYuan 单笔金额上限（元），同时保证换算成分不会溢出 int64。
const maxYuan = 10_000_000

// parseAmount 把 "35.50" 这样的元金额解析成整数分。
func parseAmount(s string) (int64, error) {
	s = strings.TrimSpace(s)
	yuanPart, centPart, hasDot := strings.Cut(s, ".")
	if !hasDot {
		centPart = "00"
	}
	if len(centPart) == 1 {
		centPart += "0"
	}
	yuan, err := strconv.ParseInt(yuanPart, 10, 64)
	if err != nil || yuan < 0 || len(centPart) != 2 {
		return 0, errors.New("金额格式不正确")
	}
	cent, err := strconv.ParseInt(centPart, 10, 64)
	if err != nil {
		return 0, errors.New("金额格式不正确")
	}
	if yuan == 0 && cent == 0 {
		return 0, errors.New("金额必须大于 0")
	}
	if yuan > maxYuan {
		return 0, errors.New("金额超出范围")
	}
	return yuan*fenPerYuan + cent, nil
}

// formatEntry 把第 no 笔账拼成四行文本。
func formatEntry(no int, amountFen int64,
	category, note string) string {
	return fmt.Sprintf(
		"第 %d 笔\n分类：%s\n金额：%d 分（%.2f 元）\n备注：%s\n",
		no, category, amountFen,
		float64(amountFen)/fenPerYuan, note)
}

// formatSummary 先算总数，再按分类名排序输出。
func formatSummary(amounts []int64,
	byCategory map[string]int64) string {
	if len(amounts) == 0 {
		return "还没有记账，先选 1 记一笔。\n"
	}
	names := make([]string, 0, len(byCategory))
	for name := range byCategory {
		names = append(names, name)
	}
	sort.Strings(names)

	var total int64
	for _, amount := range amounts {
		total += amount
	}
	result := fmt.Sprintf(
		"共 %d 笔，合计 %.2f 元\n",
		len(amounts), float64(total)/fenPerYuan)
	result += "按分类汇总：\n"
	for _, name := range names {
		amount := byCategory[name]
		result += fmt.Sprintf("%s：%d 分（%.2f 元）\n",
			name, amount,
			float64(amount)/fenPerYuan)
	}
	return result
}

// makeReader 返回一个带提示的读取函数，prompt 被闭包记住。
func makeReader(prompt string) func() (string, error) {
	return func() (string, error) {
		fmt.Print(prompt)
		var s string
		_, err := fmt.Scanln(&s)
		return s, err
	}
}

func main() {
	defer fmt.Println("已退出，数据只存在内存里。")
	fmt.Println("小账本 v0.5")

	var amounts []int64
	var categories, notes []string
	byCategory := map[string]int64{}

	readChoice := makeReader(
		"[1] 记一笔  [2] 查看  [3] 退出  请选择：")
	readCategory := makeReader("分类：")
	readAmount := makeReader("金额（元）：")
	readNote := makeReader("备注：")

loop:
	for {
		choice, err := readChoice()
		if err != nil {
			fmt.Println("只能输入 1、2 或 3，请重试。")
			continue
		}
		switch choice {
		case "1":
			nextCategory, err := readCategory()
			if err != nil {
				fmt.Println("分类读取失败，本次未记录。")
				continue
			}
			raw, err := readAmount()
			if err != nil {
				fmt.Println("金额读取失败，本次未记录。")
				continue
			}
			nextFen, err := parseAmount(raw)
			if err != nil {
				fmt.Println(err)
				continue
			}
			nextNote, err := readNote()
			if err != nil {
				fmt.Println("备注读取失败，本次未记录。")
				continue
			}
			amounts = append(amounts, nextFen)
			categories = append(categories, nextCategory)
			notes = append(notes, nextNote)
			byCategory[nextCategory] += nextFen
			fmt.Println("已记下这一笔。")
		case "2":
			if len(amounts) == 0 {
				fmt.Println("还没有记账，先选 1 记一笔。")
				continue
			}
			for i := range amounts {
				fmt.Print(formatEntry(
					i+1, amounts[i], categories[i], notes[i]))
			}
			fmt.Print(formatSummary(amounts, byCategory))
		case "3":
			break loop
		default:
			fmt.Println("只能输入 1、2 或 3，请重试。")
		}
	}
}
