# 💘 Matchmaking System (配對系統)

## 📖 系統概述
本專案是一個交友配對系統，核心目標是根據用戶的個人資料 (Individual) 尋找最匹配的對象。系統架構採用 **策略模式 (Strategy Pattern)** 與 **組合模式 (Composite Pattern)**，具備高度的擴充性，可透過邏輯閘自由組合不同的配對規則。

---

## 👤 資料實體定義 (Individual)

每位用戶具備以下屬性，系統將根據這些維度進行評分：

| 欄位 | 類型 | 說明 |
| :--- | :--- | :--- |
| **ID** | `int` | 唯一編號 (正整數)，作為排序的次要依據 |
| **Gender** | `string` | 性別 (MALE / FEMALE) |
| **Age** | `int` | 年齡 (需 ≧ 18 歲) |
| **Intro** | `string` | 自我介紹 (0~200 字) |
| **Habits** | `[]string` | 興趣清單 (例如：`["打籃球", "煮菜"]`) |
| **Coord** | `struct` | 地理座標 `(X, Y)`，用於距離計算 |

---

## 🏗️ 設計模式應用

### 1. 策略模式 (Strategy Pattern)
系統將「配對規則」抽離成 `Condition` 介面。不同的配對邏輯（距離、興趣）分別實作 `Score(a, b)` 方法，回傳分值。

### 2. 組合模式 (Composite Pattern)
透過 `And`、`Or`、`Not` 等邏輯元件，可以將基礎策略組合成複雜的評分引擎：
- **Leaf (葉子)**: `DistanceCondition`, `HabitCondition`
- **Composite (組合體)**: `AndCondition`, `OrCondition`, `NotCondition`



---

## ⌨️ 用戶輸入流程 (Input Flow)

系統提供互動式介面供管理員設定配對環境，主要由 `GetConditionFromUser()` 負責引導輸入：

### **配對模式說明**
1. **最近距離**: 優先選擇座標距離最短的對象。
2. **共同興趣最多**: 優先選擇興趣交集數量最多的對象。
3. **最遠距離 且 最沒共同興趣**: 透過 `And(Not(Distance), Not(Habits))` 組合而成。
4. **最遠距離 或 最沒共同興趣**: 透過 `Or(Not(Distance), Not(Habits))` 組合而成。

### **實作邏輯 (Go)**
```go
// GetConditionFromUser 引導用戶輸入配對策略與人數
func GetConditionFromUser() (condition.Condition, int) {
    // 1. 選擇模式 (1-4)：確保輸入合法且具備防呆機制
    // 2. 設定人數：需為正偶數以利成對配對
    // 3. 組合 Condition：根據 mode 回傳對應的策略組合
    
    // 範例：模式 3 的組合邏輯
    cond = condition.And(
        condition.Not(condition.Distance()), // 反轉距離分：越遠分越高
        condition.Not(condition.Habits()),   // 反轉興趣分：越少分越高
    )
    return cond, num
}
```
## 🚀 專案自動化工作流程 (DevOps Workflow)

本專案高度整合 **Docker** 環境，開發者無需在本機安裝 Go 環境，即可完成從檢查、編譯到執行的完整流程。

### 1. 核心設計理念
專案使用 `Makefile` 作為進入點，所有命令皆會啟動一個帶有 `-it` (Interactive TTY) 參數的臨時容器，確保開發環境的一致性，並支援終端機互動輸入。

---

### 2. 工作流程步驟

#### **第一階段：環境建置 (Setup)**
在開始開發前，須建立專用的開發映像檔：
* `make docker-build`: 建置 `my-go-app-dev` 映像檔。
* `make docker-clean`: 清除本機的開發映像檔。

#### **第二階段：程式碼維護 (Lint & Format)**
在提交程式碼前，執行自動化檢查：
* `make format`: 格式化專案程式碼 (`gofmt`)。
* `make tidy`: 整理 `go.mod` 依賴關係。
* `make staticcheck`: 執行靜態分析，揪出潛在 Bug（如：變數遮蓋、無效邏輯）。

#### **第三階段：建置與執行 (Build & Run)**
* `make build`: 
    - 啟動臨時容器並掛載主機目錄 (`$(PWD)`)。
    - 在容器內編譯二進位檔 `myapp`。
    - 編譯完成後容器自動銷毀，產出物保留於主機。
* `make run`: 
    - 啟動容器並執行 `./myapp`。
    - **支援互動**：支援鍵盤輸入 (Stdin)，可用於 `GetConditionFromUser` 等互動功能。

#### **第四階段：調試與清理 (Debug & Clean)**
* `make shell`: 進入容器內的 `bash` 環境，用於手動調試環境問題。
* `make clean`: 清除編譯產出的二進位檔與快取。

---

### 3. 指令速查表

| 指令 | 說明 | 適用情境 |
| :--- | :--- | :--- |
| `make all` | 執行檢查、格式化與編譯 | 提交代碼前的最後確認 |
| `make run` | 執行現有的編譯檔 | 測試配對邏輯與互動 |
| `make shell` | 進入容器內部 | 檢查路徑、權限或執行環境 |
| `make staticcheck` | 靜態程式碼分析 | 排除 99 分或 logic error 等潛在問題 |