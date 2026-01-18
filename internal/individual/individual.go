package individual

import (
	"fmt"
	"math/rand"
	"strings"
)

// Gender 類型
type Gender string

const (
	MALE   Gender = "MALE"
	FEMALE Gender = "FEMALE"
)

type Coord struct {
	X int
	Y int
}

type Individual struct {
	ID     int
	Gender Gender
	Age    int
	Intro  string
	Habits []string
	Coord  Coord
}


func (i Individual) String() string {
	return fmt.Sprintf(
		"ID: %02d | %-6s | %d歲 | 自我介紹: %s | 興趣: %v | 座標: (%d,%d)",
		i.ID,
		i.Gender,
		i.Age,
		i.Intro,
		i.Habits,
		i.Coord.X,
		i.Coord.Y,
	)
}

// 隨機產生性別
func randomGender() Gender {
	if rand.Intn(2) == 0 {
		return MALE
	}
	return FEMALE
}

func randomIntro() string {
	length := rand.Intn(21) // 縮短一點方便測試輸出
	letters := []rune("abcdefghijklmnopqrstuvwxyz ")
	sb := strings.Builder{}
	for i := 0; i < length; i++ {
		sb.WriteRune(letters[rand.Intn(len(letters))])
	}
	return sb.String()
}

func randomHabits() []string {
	allHabits := []string{
		"打籃球", "煮菜", "玩遊戲", "唱歌", "跳舞",
		"游泳", "看書", "旅遊", "跑步", "攝影",
		"健身", "聽音樂", "爬山", "潛水", "寫程式",
		"追劇", "逛街", "冥想", "繪畫", "彈鋼琴",
		"露營", "衝浪", "滑板", "攀岩", "羽球",
	}
	num := rand.Intn(3) + 1
	habits := make([]string, 0, num)
	perm := rand.Perm(len(allHabits))
	for i := 0; i < num; i++ {
		habits = append(habits, allHabits[perm[i]])
	}
	return habits
}

func GenerateIndividual(id int) Individual {
	return Individual{
		ID:     id,
		Gender: randomGender(),
		Age:    rand.Intn(50) + 18,
		Intro:  randomIntro(),
		Habits: randomHabits(),
		Coord:  Coord{X: rand.Intn(101), Y: rand.Intn(101)},
	}
}

func GenerateBatch(n int) []Individual {
	batch := make([]Individual, 0, n)
	for i := 1; i <= n; i++ {
		batch = append(batch, GenerateIndividual(i))
	}
	return batch
}
