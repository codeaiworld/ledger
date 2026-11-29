package main

import "fmt"

// fenPerYuan 把「元」换算成「分」，金额统一用分存储。
const fenPerYuan = 100

func main() {
	fmt.Println("小账本 v0.3")

	var category string
	var amountFen int64
	var note string
	var hasRecord bool

loop:
	for {
		fmt.Print("[1] 记一笔  [2] 查看  [3] 退出  请选择：")

		var choice string
		if _, err := fmt.Scanln(&choice); err != nil {
			fmt.Println("只能输入 1、2 或 3，请重试。")
			continue
		}

		switch choice {
		case "1":
			fmt.Print("分类：")
			fmt.Scanln(&category)
			fmt.Print("金额（分）：")
			if _, err := fmt.Scanln(&amountFen); err != nil {
				fmt.Println("金额要填整数分，本次未记录。")
				continue
			}
			fmt.Print("备注：")
			fmt.Scanln(&note)
			hasRecord = true
			fmt.Println("已记下这一笔。")
		case "2":
			switch {
			case !hasRecord:
				fmt.Println("还没有记账，先选 1 记一笔。")
			default:
				fmt.Printf("分类：%s\n", category)
				fmt.Printf("金额：%d 分（%.2f 元）\n",
					amountFen, float64(amountFen)/fenPerYuan)
				fmt.Printf("备注：%s\n", note)
			}
		case "3":
			break loop
		default:
			fmt.Println("只能输入 1、2 或 3，请重试。")
		}
	}

	fmt.Println("已退出，数据只存在内存里。")
}
