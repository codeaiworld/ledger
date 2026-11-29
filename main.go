package main

import "fmt"

// fenPerYuan 把「元」换算成「分」，金额统一用分存储。
const fenPerYuan = 100

func main() {
	fmt.Println("小账本 v0.2")

	category := "餐饮"
	amountFen := int64(3550)
	note := "午饭"

	fmt.Printf("分类：%s\n", category)
	fmt.Printf("金额：%d 分（%.2f 元）\n",
		amountFen, float64(amountFen)/fenPerYuan)
	fmt.Printf("备注：%s\n", note)
}
