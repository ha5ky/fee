package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
)

type RoomUsage struct {
	Room      string
	Last      float64
	Current   float64
	Usage     float64
	ShareCost float64
}

func parseData(data string) ([]RoomUsage, error) {
	if strings.TrimSpace(data) == "" {
		return nil, nil
	}
	parts := strings.Split(data, ";")
	var usages []RoomUsage

	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		roomParts := strings.Split(p, ":")
		if len(roomParts) != 2 {
			return nil, fmt.Errorf("数据格式错误: %s", p)
		}
		room := roomParts[0]
		values := strings.Split(roomParts[1], ",")
		if len(values) != 2 {
			return nil, fmt.Errorf("房间 %s 数据格式错误，应为: 上月,本月", room)
		}
		last, err1 := strconv.ParseFloat(strings.TrimSpace(values[0]), 64)
		curr, err2 := strconv.ParseFloat(strings.TrimSpace(values[1]), 64)
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("房间 %s 数据中包含非数字", room)
		}
		usages = append(usages, RoomUsage{
			Room:    room,
			Last:    last,
			Current: curr,
			Usage:   curr - last,
		})
	}
	return usages, nil
}

func calculate(usages []RoomUsage, total float64) []RoomUsage {
	if len(usages) == 0 {
		return usages
	}
	var totalUsage float64
	for _, u := range usages {
		totalUsage += u.Usage
	}

	for i := range usages {
		usages[i].ShareCost = (usages[i].Usage / totalUsage) * total
	}
	return usages
}

func printResult(usages []RoomUsage, total float64, item string) {
	if len(usages) == 0 {
		return
	}
	fmt.Printf("\n===== %s费计算结果 =====\n", item)
	var totalUsage float64
	for _, u := range usages {
		fmt.Printf("房间 %s: 用%s %.2f, 应付 %.2f 元\n", u.Room, item, u.Usage, u.ShareCost)
		totalUsage += u.Usage
	}
	fmt.Printf("---------------------------\n")
	fmt.Printf("总用%s量: %.2f, 总%s费: %.2f 元\n", item, totalUsage, item, total)
}

type CalculationRequest struct {
	ElectricData  string  `json:"electricData"`
	ElectricTotal float64 `json:"electricTotal"`
	WaterData     string  `json:"waterData"`
	WaterTotal    float64 `json:"waterTotal"`
}

type CalculationResponse struct {
	ElectricResult string `json:"electricResult"`
	WaterResult    string `json:"waterResult"`
	TotalResult    string `json:"totalResult"`
}

func calculateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "仅支持POST方法", http.StatusMethodNotAllowed)
		return
	}

	var req CalculationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "请求数据无效", http.StatusBadRequest)
		return
	}

	eUsages, err := parseData(req.ElectricData)
	if err != nil {
		http.Error(w, fmt.Sprintf("电费数据错误: %v", err), http.StatusBadRequest)
		return
	}
	eUsages = calculate(eUsages, req.ElectricTotal)

	wUsages, err := parseData(req.WaterData)
	if err != nil {
		http.Error(w, fmt.Sprintf("水费数据错误: %v", err), http.StatusBadRequest)
		return
	}
	wUsages = calculate(wUsages, req.WaterTotal)

	var electricResult, waterResult, totalResult strings.Builder

	// Electric usage
	electricResult.WriteString(fmt.Sprintf("===== 电费计算结果 =====\n"))
	var totalElectricUsage float64
	for _, u := range eUsages {
		electricResult.WriteString(fmt.Sprintf("房间 %s: 用电 %.2f, 应付 %.2f 元\n", u.Room, u.Usage, u.ShareCost))
		totalElectricUsage += u.Usage
	}
	electricResult.WriteString(fmt.Sprintf("---------------------------\n"))
	electricResult.WriteString(fmt.Sprintf("总用电量: %.2f, 总电费: %.2f 元\n", totalElectricUsage, req.ElectricTotal))

	// Water usage
	waterResult.WriteString(fmt.Sprintf("\n===== 水费计算结果 =====\n"))
	var totalWaterUsage float64
	for _, u := range wUsages {
		waterResult.WriteString(fmt.Sprintf("房间 %s: 用水 %.2f, 应付 %.2f 元\n", u.Room, u.Usage, u.ShareCost))
		totalWaterUsage += u.Usage
	}
	waterResult.WriteString(fmt.Sprintf("---------------------------\n"))
	waterResult.WriteString(fmt.Sprintf("总用水量: %.2f, 总水费: %.2f 元\n", totalWaterUsage, req.WaterTotal))

	// Total costs
	totalResult.WriteString(fmt.Sprintf("\n===== 房间合计应付 =====\n"))
	totalMap := make(map[string]float64)
	eCostMap := make(map[string]float64)
	wCostMap := make(map[string]float64)

	for _, e := range eUsages {
		totalMap[e.Room] += e.ShareCost
		eCostMap[e.Room] = e.ShareCost
	}
	for _, w := range wUsages {
		totalMap[w.Room] += w.ShareCost
		wCostMap[w.Room] = w.ShareCost
	}

	for room, totalCost := range totalMap {
		totalResult.WriteString(fmt.Sprintf("房间 %s: 电费 %.2f + 水费 %.2f = 合计 %.2f 元\n", room, eCostMap[room], wCostMap[room], totalCost))
	}
	totalResult.WriteString(fmt.Sprintf("=========================\n"))

	resp := CalculationResponse{
		ElectricResult: electricResult.String(),
		WaterResult:    waterResult.String(),
		TotalResult:    totalResult.String(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func main() {
	http.Handle("/", http.FileServer(http.Dir("./frontend")))
	http.HandleFunc("/calculate", calculateHandler)

	fmt.Println("服务器启动于 http://localhost:8081")
	if err := http.ListenAndServe(":8081", nil); err != nil {
		fmt.Fprintf(os.Stderr, "启动服务器失败: %v\n", err)
		os.Exit(1)
	}
}
