package main

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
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

// Record 是一笔账。
type Record struct {
	ID        int64
	AmountFen int64
	Category  string
	Note      string
	Created   time.Time
}

// String 让 fmt 直接打印出一笔账。
func (r Record) String() string {
	return fmt.Sprintf(
		"第 %d 笔\n分类：%s\n金额：%d 分（%.2f 元）\n备注：%s\n时间：%s\n",
		r.ID, r.Category, r.AmountFen,
		float64(r.AmountFen)/fenPerYuan, r.Note,
		r.Created.Format("2006-01-02 15:04:05"))
}

// Ledger 管理所有记录和下一个可用 ID。
type Ledger struct {
	records []Record
	nextID  int64
}

// NewLedger 创建一个空账本，第一笔的 ID 是 1。
func NewLedger() *Ledger {
	return &Ledger{nextID: 1}
}

// Add 记一笔账，返回分配到的 ID。
func (l *Ledger) Add(amountFen int64, category, note string) int64 {
	id := l.nextID
	l.nextID++
	l.records = append(l.records, Record{
		ID:        id,
		AmountFen: amountFen,
		Category:  category,
		Note:      note,
		Created:   time.Now(),
	})
	return id
}

// Get 按 ID 查找一笔账。
func (l *Ledger) Get(id int64) (Record, bool) {
	for _, r := range l.records {
		if r.ID == id {
			return r, true
		}
	}
	return Record{}, false
}

// List 返回账本里的所有记录。
func (l *Ledger) List() []Record {
	return l.records
}

// TotalByCategory 按分类累加金额。
func (l *Ledger) TotalByCategory() map[string]int64 {
	totals := make(map[string]int64)
	for _, r := range l.records {
		totals[r.Category] += r.AmountFen
	}
	return totals
}

// Summary 返回合计与分类汇总的文本。
func (l *Ledger) Summary() string {
	if len(l.records) == 0 {
		return "还没有记账，先选 1 记一笔。\n"
	}
	totals := l.TotalByCategory()
	names := make([]string, 0, len(totals))
	for name := range totals {
		names = append(names, name)
	}
	sort.Strings(names)

	var total int64
	for _, r := range l.records {
		total += r.AmountFen
	}
	result := fmt.Sprintf("共 %d 笔，合计 %.2f 元\n",
		len(l.records), float64(total)/fenPerYuan)
	result += "按分类汇总：\n"
	for _, name := range names {
		amount := totals[name]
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
	fmt.Println("小账本 v0.6")

	ledger := NewLedger()

	readChoice := makeReader(
		"[1] 记一笔  [2] 查看  [3] 查一笔  [4] 退出  请选择：")
	readCategory := makeReader("分类：")
	readAmount := makeReader("金额（元）：")
	readNote := makeReader("备注：")
	readID := makeReader("编号：")

loop:
	for {
		choice, err := readChoice()
		if err != nil {
			fmt.Println("只能输入 1 到 4，请重试。")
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
			id := ledger.Add(nextFen, nextCategory, nextNote)
			fmt.Printf("已记下第 %d 笔。\n", id)
		case "2":
			records := ledger.List()
			if len(records) == 0 {
				fmt.Println("还没有记账，先选 1 记一笔。")
				continue
			}
			for _, r := range records {
				fmt.Print(r)
			}
			fmt.Print(ledger.Summary())
		case "3":
			rawID, err := readID()
			if err != nil {
				fmt.Println("编号读取失败，本次未查询。")
				continue
			}
			id, err := strconv.ParseInt(rawID, 10, 64)
			if err != nil {
				fmt.Println("编号必须是数字。")
				continue
			}
			record, ok := ledger.Get(id)
			if !ok {
				fmt.Printf("没有第 %d 笔。\n", id)
				continue
			}
			fmt.Print(record)
		case "4":
			break loop
		default:
			fmt.Println("只能输入 1 到 4，请重试。")
		}
	}
}
