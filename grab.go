package main

import (
	"encoding/json"
	"fmt"
	"flag"
	"bufio"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gocolly/colly/v2"
)

type Lot struct {
	Title   string  `json:"title"`
	Price   float64 `json:"price"`
	Seller  string  `json:"seller"`
	Reviews int     `json:"reviews"`
	OnSite  string  `json:"on_site"`
	URL     string  `json:"url"`
}

// Регулярка для извлечения числа подписчиков из названия
var subsRe = regexp.MustCompile(`(\d[\d\s\.]*)\s*(?:ПОДПИСЧИК|ПОДПИСЧ|ПОДПИШИК|SUBSCRIB|SUBS|ЗАЯВОК|УЧАСТНИК)`)

func extractSubs(title string) int {
	m := subsRe.FindStringSubmatch(strings.ToUpper(title))
	if len(m) < 2 {
		return 0
	}
	numStr := strings.ReplaceAll(m[1], " ", "")
	numStr = strings.ReplaceAll(numStr, ".", "")
	numStr = strings.ReplaceAll(numStr, ",", "")
	n, _ := strconv.Atoi(numStr)
	return n
}

func main() {
	urlFlag := flag.String("url", "", "URL категории FunPay (если пусто — спросит интерактивно)")
	flag.Parse()

	targetURL := *urlFlag

	
	if targetURL == "" {
		fmt.Println("=== FunPay Parser ===")
		fmt.Println("Примеры URL:")
		fmt.Println("  https://funpay.com/lots/702/  — Каналы Telegram")
		fmt.Println()

		reader := bufio.NewReader(os.Stdin)
		fmt.Print("Введи URL категории (Enter — /lots/702/): ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "" {
			targetURL = "https://funpay.com/lots/702/"
		} else {
			targetURL = input
		}
	}

	
	if !strings.HasPrefix(targetURL, "https://funpay.com/") {
		fmt.Println("❌ URL должен начинаться с https://funpay.com/")
		os.Exit(1)
	}

	
	reCat := regexp.MustCompile(`/lots/(\d+)/?`)
	m := reCat.FindStringSubmatch(targetURL)
	categoryID := "unknown"
	if len(m) > 1 {
		categoryID = m[1]
	}

	fmt.Printf("\n🎯 Цель: %s\n", targetURL)
	fmt.Printf("📁 Файл результата: lots_%s.json\n\n", categoryID)

	
	c := colly.NewCollector(
		colly.MaxDepth(1),
		colly.AllowedDomains("funpay.com", "www.funpay.com"),
	)

	c.UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"

	c.Limit(&colly.LimitRule{
		DomainGlob:  "*",
		Parallelism: 1,
		Delay:       2 * time.Second,
	})

	c.SetRequestTimeout(15 * time.Second)

	var (
		lots   []Lot
		lotsMu sync.Mutex
	)

	c.OnHTML("a.tc-item", func(e *colly.HTMLElement) {
		title := strings.TrimSpace(e.ChildText(".tc-desc-text"))
		if title == "" {
			return
		}

		priceStr := e.ChildAttr(".tc-price", "data-s")
		var price float64
		fmt.Sscanf(priceStr, "%f", &price)

		seller := strings.TrimSpace(e.ChildText(".media-user-name"))
		onSite := strings.TrimSpace(e.ChildText(".media-user-info"))

		var reviews int
		fmt.Sscanf(strings.TrimSpace(e.ChildText(".rating-mini-count")), "%d", &reviews)

		lot := Lot{
			Title:   title,
			Price:   price,
			Seller:  seller,
			Reviews: reviews,
			OnSite:  onSite,
			URL:     e.Request.AbsoluteURL(e.Attr("href")),
		}

		lotsMu.Lock()
		lots = append(lots, lot)
		lotsMu.Unlock()

		short := []rune(title)
		if len(short) > 40 {
			short = append(short[:40], '…')
		}
		fmt.Printf("💰 %.2f ₽ — %s (%s)\n", price, seller, string(short))
	})

	c.OnError(func(r *colly.Response, err error) {
		fmt.Println("Ошибка:", r.Request.URL, "—", err)
	})

	c.Visit(targetURL)
	c.Wait()

	
	if lots == nil {
		lots = []Lot{}
	}

	filename := fmt.Sprintf("lots_%s.json", categoryID)
	data, _ := json.MarshalIndent(lots, "", "  ")
	os.WriteFile(filename, data, 0644)
	fmt.Printf("\n✅ Собрано лотов: %d → %s\n", len(lots), filename)

	
	printAnalytics(lots)
}

// Отчёт по собранным лотам
func printAnalytics(lots []Lot) {
	if len(lots) == 0 {
		fmt.Println("Нет данных для анализа")
		return
	}

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("📊 АНАЛИТИКА ПО КАТЕГОРИИ")
	fmt.Println(strings.Repeat("=", 60))

	// --- 1. Общая статистика ---
	prices := make([]float64, 0, len(lots))
	var sum float64
	minP, maxP := lots[0].Price, lots[0].Price
	for _, l := range lots {
		prices = append(prices, l.Price)
		sum += l.Price
		if l.Price < minP {
			minP = l.Price
		}
		if l.Price > maxP {
			maxP = l.Price
		}
	}
	sort.Float64s(prices)
	median := prices[len(prices)/2]
	avg := sum / float64(len(prices))

	fmt.Println("\n💰 ЦЕНЫ")
	fmt.Printf("  Всего лотов:     %d\n", len(lots))
	fmt.Printf("  Средняя цена:    %.2f ₽\n", avg)
	fmt.Printf("  Медианная цена:  %.2f ₽\n", median)
	fmt.Printf("  Минимум:         %.2f ₽\n", minP)
	fmt.Printf("  Максимум:        %.2f ₽\n", maxP)

	// --- 2. Топ продавцов по количеству лотов ---
	sellerCount := make(map[string]int)
	sellerSum := make(map[string]float64)
	for _, l := range lots {
		if l.Seller == "" {
			continue
		}
		sellerCount[l.Seller]++
		sellerSum[l.Seller] += l.Price
	}

	type SC struct {
		Name  string
		Count int
		Sum   float64
	}
	var sellers []SC
	for name, cnt := range sellerCount {
		sellers = append(sellers, SC{name, cnt, sellerSum[name]})
	}
	sort.Slice(sellers, func(i, j int) bool {
		return sellers[i].Count > sellers[j].Count
	})

	fmt.Println("\n🏆 ТОП-10 ПРОДАВЦОВ (по количеству лотов)")
	for i, s := range sellers {
		if i >= 10 {
			break
		}
		avgSeller := s.Sum / float64(s.Count)
		fmt.Printf("  %2d. %-20s %4d лотов | средняя %.2f ₽\n",
			i+1, truncate(s.Name, 20), s.Count, avgSeller)
	}

	// --- 3. Топ по цене за подписчика ---
	type PPS struct {
		Lot      Lot
		Subs     int
		PricePer float64
	}
	var ppsList []PPS
	for _, l := range lots {
		subs := extractSubs(l.Title)
		if subs > 0 && l.Price > 0 {
			ppsList = append(ppsList, PPS{l, subs, l.Price / float64(subs)})
		}
	}
	sort.Slice(ppsList, func(i, j int) bool {
		return ppsList[i].PricePer < ppsList[j].PricePer
	})

	fmt.Println("\n💎 ТОП-10 ПО ЦЕНЕ ЗА ПОДПИСЧИКА (дешевле = выгоднее)")
	if len(ppsList) == 0 {
		fmt.Println("  Не удалось извлечь число подписчиков ни из одного названия")
	} else {
		for i, p := range ppsList {
			if i >= 10 {
				break
			}
			fmt.Printf("  %2d. %.4f ₽/подп | %d подп. за %.0f ₽ | %s\n",
				i+1, p.PricePer, p.Subs, p.Lot.Price, truncate(p.Lot.Seller, 15))
		}
	}

	// --- 4. Топ по абсолютной цене ---
	sort.Slice(lots, func(i, j int) bool {
		return lots[i].Price > lots[j].Price
	})

	fmt.Println("\n👑 ТОП-5 САМЫХ ДОРОГИХ ЛОТОВ")
	for i := 0; i < 5 && i < len(lots); i++ {
		l := lots[i]
		fmt.Printf("  %d. %.2f ₽ | %s\n     %s\n",
			i+1, l.Price, truncate(l.Seller, 20), truncate(l.Title, 70))
	}

	fmt.Println("\n🪙 ТОП-5 САМЫХ ДЕШЁВЫХ ЛОТОВ")
	sort.Slice(lots, func(i, j int) bool {
		return lots[i].Price < lots[j].Price
	})
	for i := 0; i < 5 && i < len(lots); i++ {
		l := lots[i]
		fmt.Printf("  %d. %.2f ₽ | %s\n     %s\n",
			i+1, l.Price, truncate(l.Seller, 20), truncate(l.Title, 70))
	}

	fmt.Println("\n" + strings.Repeat("=", 60))
}

// truncate обрезает строку по рунам
func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}