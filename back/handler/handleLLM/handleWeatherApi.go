package handleLLM

import (
	"encoding/json"
	"fmt"
	"github.com/agnivade/levenshtein"
	"github.com/mozillazg/go-pinyin"
	"github.com/sirupsen/logrus"
	"github.com/xuri/excelize/v2"
	"io/ioutil"
	"net/http"
	"strings"
	"time"
)

type Result struct {
	Status   string            `json:"status"`
	Count    string            `json:"count"`
	Info     string            `json:"info"`
	Infocode string            `json:"infocode"`
	Lives    []WeatherResponse `json:"lives"`
}

// 模拟天气API返回结构体（根据实际API调整）
type WeatherResponse struct {
	Province         string `json:"province"`
	City             string `json:"city"`
	Weather          string `json:"weather"`
	Temperature      string `json:"temperature"`
	WindDirection    string `json:"winddirection"`
	WindPower        string `json:"windpower"`
	Humidity         string `json:"humidity"`
	ReportTime       string `json:"reporttime"`
	TemperatureFloat string `json:"temperature_float"`
	HumidityFloat    string `json:"humidity_float"`
}

type CityInfo struct {
	CityName string `json:"cityName"`
	Pinyin   string `json:"pinyin"`
	Adcode   string `json:"adcode"`
	Citycode string `json:"citycode"`
}

func callWeatherApi(city string, resultChan *chan string, errChan *chan error) {

	var weiKey string = "f5a218a7de971da119644380d127a58f"

	cityMap, err := LoadCityMap("./handler/handleLLM/cityCode.xlsx")
	if err != nil {
		*errChan <- fmt.Errorf("城市代码加载失败: %w", err)
		return
	}
	cityInfo, ok := FindCity(cityMap, city)
	if !ok {
		*errChan <- fmt.Errorf("未找到城市: %s", city)
		return
	}
	// api
	url := fmt.Sprintf("https://restapi.amap.com/v3/weather/weatherInfo?city=%s&key=%s", cityInfo.Adcode, weiKey)

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		*errChan <- fmt.Errorf("请求天气接口失败: %w", err)
		return
	}
	defer resp.Body.Close()
	logrus.Info("请求成功", resp.Body)
	if resp.StatusCode != http.StatusOK {
		*errChan <- fmt.Errorf("天气接口返回状态码: %d", resp.StatusCode)
		return
	}

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		*errChan <- fmt.Errorf("读取天气接口响应失败: %w", err)
		return
	}

	var resultBody Result
	if err := json.Unmarshal(body, &resultBody); err != nil {
		*errChan <- fmt.Errorf("解析天气接口响应失败: %w", err)
		return
	}

	weatherResp := resultBody.Lives[0]
	bytes, err := json.Marshal(weatherResp)
	if err != nil {
		*errChan <- fmt.Errorf("JSON编码失败: %w", err)
		return
	}
	// 组装结果字符串
	result := string(bytes)

	// 异步返回结果
	*resultChan <- result
}

func LoadCityMap(filepath string) (map[string]CityInfo, error) {
	f, err := excelize.OpenFile(filepath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sheetName := f.GetSheetName(0)
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, err
	}

	cityMap := make(map[string]CityInfo)
	for i, row := range rows {
		// 跳过表头
		if i < 1 || len(row) != 3 {
			continue
		}
		city := strings.TrimSpace(row[0])
		adcode := strings.TrimSpace(row[1])
		citycode := strings.TrimSpace(row[2])

		// 用 city 和 district 作为 key 都存一份
		//key1 := strings.TrimSuffix(city, "市")
		cityMap[city] = CityInfo{
			CityName: city,
			Adcode:   adcode,
			Citycode: citycode,
		}
	}

	return cityMap, nil
}

// 查找城市编码
func FindCity(cityMap map[string]CityInfo, name string) (CityInfo, bool) {
	name = strings.TrimSpace(name)
	namePinyin := ConvertToPinyin(name)
	suffixes := []string{"市", "区", "县"}

	// 完整匹配
	if city, ok := cityMap[name]; ok {
		return city, true
	}

	// 尝试加后缀匹配
	for _, suffix := range suffixes {
		fullName := name + suffix
		if city, ok := cityMap[fullName]; ok {
			return city, true
		}
	}

	// 拼音完全匹配
	for _, city := range cityMap {
		if namePinyin == city.Pinyin {
			return city, true
		}
	}

	// 拼音前缀匹配
	for _, city := range cityMap {
		if strings.HasPrefix(city.Pinyin, namePinyin) {
			return city, true
		}
	}

	// 5. 编辑距离容错兜底
	var bestMatch CityInfo
	bestScore := 1000
	found := false

	for _, city := range cityMap {
		// 控制最大长度差
		if abs(len(namePinyin)-len(city.Pinyin)) > 3 {
			continue
		}

		score := levenshtein.ComputeDistance(city.Pinyin, namePinyin)
		if score < bestScore {
			bestScore = score
			bestMatch = city
			found = true
		}
	}

	if found && bestScore <= 3 {
		// 编辑距离小于3才算有效匹配（根据你的容忍度可以调）
		return bestMatch, true
	}

	return CityInfo{}, false
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func BuildCityMap(cities []CityInfo) map[string]CityInfo {
	CityMap := make(map[string]CityInfo)
	for _, city := range cities {
		pinyinName := ConvertToPinyin(city.CityName)
		city.Pinyin = pinyinName
		CityMap[city.CityName] = city
	}
	return CityMap
}

func ConvertToPinyin(name string) string {
	args := pinyin.NewArgs()
	return strings.Join(pinyin.LazyPinyin(name, args), "")
}
