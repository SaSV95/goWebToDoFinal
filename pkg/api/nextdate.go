package api

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const DateForm = "20060102"

var TaskDel = errors.New("пустая строка repeat, задача может быть удалена")

func afterNow(date, now time.Time) bool {
	if date.After(now) {
		return true
	}
	return false
}

func monthDays(y int, m time.Month) int {
	// (m+1) нулевой день месяца x = последний день месяца, который идет перед x
	return time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	nowS := r.FormValue("now")
	dateS := r.FormValue("date")
	repeatS := r.FormValue("repeat")

	if nowS == "" {
		nowS = time.Now().UTC().Format(DateForm)
	}

	nowT, err := time.ParseInLocation(DateForm, nowS, time.UTC)
	if err != nil {
		http.Error(w, "ошибка парсинга now", http.StatusBadRequest)
		return
	}

	nextDate, err := NextDate(nowT, dateS, repeatS)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}

	fmt.Fprintln(w, nextDate)
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	date, err := time.ParseInLocation(DateForm, dstart, time.UTC)
	if err != nil {
		return "", fmt.Errorf("ошибка парсинга исходного времени отсчёта: %w", err)
	}

	splitRep := strings.Split(repeat, " ")

	if strings.TrimSpace(repeat) == "" {
		return "", TaskDel
	}

	dateType := splitRep[0]

	var intoNum int
	if len(splitRep) == 1 {
		if dateType != "y" {
			return "", fmt.Errorf("не указаны даты у типа '%s' или неверный формат", dateType)
		}
		intoNum = 1
	}

	var dateConv = date
	switch dateType {
	case "d":
		if len(splitRep) == 2 {
			intoNum, err = strconv.Atoi(splitRep[1])
			if err != nil {
				return "", fmt.Errorf("ошибка конвертации строки в интервал дней: %w", err)
			}
		}
		if intoNum > 400 || intoNum <= 0 {
			return "", fmt.Errorf("требуется интервал дней от 1 до 400, получено: %d", intoNum)
		}
		for {
			dateConv = dateConv.AddDate(0, 0, intoNum)
			if afterNow(dateConv, now) {
				break
			}
		}
	case "y":
		if len(splitRep) > 1 {
			return "", fmt.Errorf("тип '%s' не требует дополнительных уточнений", dateType)
		}
		for {
			dateConv = dateConv.AddDate(1, 0, 0)
			if afterNow(dateConv, now) {
				break
			}
		}
	case "w":
		if len(splitRep) > 2 {
			return "", fmt.Errorf("неверный формат типа '%s' и дней недели", dateType)
		}

		var weekday [8]bool
		splitDays := strings.Split(splitRep[1], ",")

		for _, day := range splitDays {
			dayNum, err := strconv.Atoi(day)
			if err != nil {
				return "", fmt.Errorf("ошибка конвертации строки '%s' в день недели: %w", day, err)
			}
			if dayNum > 7 || dayNum < 1 {
				return "", fmt.Errorf("получен день недели %d, день недели должен быть от 1 до 7", dayNum)
			}
			weekday[dayNum] = true
		}

		for {
			if afterNow(dateConv, now) {
				checkW := int(dateConv.Weekday())
				if checkW == 0 {
					checkW = 7
				}

				if weekday[checkW] {
					return dateConv.Format(DateForm), nil
				}
			}
			dateConv = dateConv.AddDate(0, 0, 1)
		}
	case "m":
		if len(splitRep) > 3 {
			return "", fmt.Errorf("неверный формат типа '%s'\n", dateType)
		}

		var day [32]bool
		var month [13]bool
		var isNegativeOne, isNegativeTwo bool

		splitDays := strings.Split(splitRep[1], ",")

		for _, d := range splitDays {
			dayNum, err := strconv.Atoi(d)
			if err != nil {
				return "", fmt.Errorf("ошибка конвертации строки '%s' в день месяца: %w", d, err)
			}
			if dayNum > 0 && dayNum <= 31 {
				day[dayNum] = true
			} else if dayNum == -1 {
				isNegativeOne = true
			} else if dayNum == -2 {
				isNegativeTwo = true
			} else {
				return "", fmt.Errorf("получен день месяца %d, день месяца должен быть от 1 до 31 или -1,-2", dayNum)
			}
		}

		if len(splitRep) == 3 {
			splitMonths := strings.Split(splitRep[2], ",")
			for _, m := range splitMonths {
				monthNum, err := strconv.Atoi(m)
				if err != nil {
					return "", fmt.Errorf("ошибка конвертации строки '%s' в месяц: %w", m, err)
				}
				if monthNum > 12 || monthNum < 1 {
					return "", fmt.Errorf("получен месяц %d, месяц должен быть от 1 до 12", monthNum)
				}
				month[monthNum] = true
			}
		} else {
			for i := 1; i < 13; i++ {
				month[i] = true
			}
		}

		for {
			if afterNow(dateConv, now) {
				currM := int(dateConv.Month())
				currD := dateConv.Day()

				if month[currM] {
					isMatch := day[currD]
					if !isMatch {
						lastD := monthDays(dateConv.Year(), dateConv.Month())
						if (currD == lastD && isNegativeOne) || (currD == lastD-1 && isNegativeTwo) {
							isMatch = true
						}
					}
					if isMatch {
						return dateConv.Format(DateForm), nil
					}
				}
			}
			dateConv = dateConv.AddDate(0, 0, 1)
		}
	default:
		return "", fmt.Errorf("недопустимый тип: %s", dateType)
	}

	return dateConv.Format(DateForm), nil
}
