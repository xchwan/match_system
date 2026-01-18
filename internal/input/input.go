package input

import (
	"bufio"
	"fmt"
	"os"
	"strconv"

	"github.com/xchwan/match_system/internal/condition"
)

func GetConditionFromUser() (condition.Condition, int) {
	var mode int
	var num int
	var err error

	scanner := bufio.NewScanner(os.Stdin)

	// 讀使用者選項
	for {
		fmt.Println("選擇分類方式:\n" +
			"1: 最近距離\n" +
			"2: 共同興趣最多\n" +
			"3: 最遠距離且最沒共同興趣\n" +
			"4: 最遠距離或最沒共同興趣\n" +
			"輸入 1~4: ")
		if !scanner.Scan() {
			fmt.Printf("Scanner 停止運作，原因: %v\n", scanner.Err())
			break
		}
		line := scanner.Text()
		if line == "" {
			continue
		}
		mode, err = strconv.Atoi(line)
		if err == nil && mode >= 1 && mode <= 4 {
			break
		}
		fmt.Println("輸入錯誤，請重新輸入")
	}

	// 讀分類人數，必須是偶數
	for {
		fmt.Print("輸入分類人數(偶數): ")
		if !scanner.Scan() {
			break
		}
		line := scanner.Text()
		if line == "" {
			continue
		}
		num, err = strconv.Atoi(line)
		if err == nil && num > 0 && num%2 == 0 {
			break
		}
		fmt.Println("輸入錯誤，請輸入正偶數")
	}

	// 根據選項建立 condition
	var cond condition.Condition
	switch mode {
	case 1:
		cond = condition.Distance()
	case 2:
		cond = condition.Habits()
	case 3:
		cond = condition.And(
			condition.Not(condition.Distance()),
			condition.Not(condition.Habits()),
		)
	case 4:
		cond = condition.Or(
			condition.Not(condition.Distance()),
			condition.Not(condition.Habits()),
		)
	}

	return cond, num
}
