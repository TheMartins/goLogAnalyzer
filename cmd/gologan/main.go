package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// finalDurationRe matches the duration inside a '[Duração: Nms]' token.
var finalDurationRe = regexp.MustCompile(`(?i)\[dura[^:]*:\s*(-?\d+)\s*ms\]`)

type Stats struct {
	TotalSuccess     int
	TotalTimeout     int
	TotalRetries     int
	Above1000ms      int
	Above2000ms      int
	Above3000ms      int
	Above4000ms      int
	Above5000ms      int
	Above6000ms      int
	Above7000ms      int
	Durations        []int
	TimeoutDurations []int
	RTTValues        []int
	// Estatísticas de duração total (linha final)
	TotalConsultas         int
	ConsultaAbove0Til999ms int
	ConsultaAbove1000ms    int
	ConsultaAbove2000ms    int
	ConsultaAbove3000ms    int
	ConsultaAbove4000ms    int
	ConsultaAbove5000ms    int
	ConsultaAbove6000ms    int
	ConsultaAbove7000ms    int
	ConsultaDurations      []int
	// per-period aggregations (Madrugada, Manhã, Tarde, Noite)
	SuccessCountsByPeriod     map[string]int
	SuccessDurationsByPeriod  map[string][]int
	ConsultaCountsByPeriod    map[string]int
	ConsultaDurationsByPeriod map[string][]int
	// Error counts
	TotalErrors    int
	ErrorsByPeriod map[string]int
	// Raw error lines (for exporting when requested)
	ErrorsLines []string
	// Coleta counts
	TotalColetaBiometria int
	TotalColetaRegistro  int
}

func main() {
	errorsOut := flag.String("errors-out", "", "path to write collected error lines")
	flag.Parse()
	inputs := flag.Args()

	// Support when user places -errors-out after positional args (flag package stops at first non-flag).
	// Accept forms: -errors-out path  or -errors-out=path
	for i := 0; i < len(inputs); i++ {
		if inputs[i] == "-errors-out" || inputs[i] == "--errors-out" {
			if i+1 < len(inputs) {
				*errorsOut = inputs[i+1]
				// remove these two entries from inputs
				inputs = append(inputs[:i], inputs[i+2:]...)
				i--
			} else {
				fmt.Println("flag -errors-out requires a path")
				os.Exit(1)
			}
		} else if strings.HasPrefix(inputs[i], "-errors-out=") || strings.HasPrefix(inputs[i], "--errors-out=") {
			parts := strings.SplitN(inputs[i], "=", 2)
			if len(parts) == 2 {
				*errorsOut = parts[1]
				// remove this entry
				inputs = append(inputs[:i], inputs[i+1:]...)
				i--
			}
		}
	}

	if len(inputs) < 1 {
		fmt.Println("Uso: go run analyzer.go <arquivo_log> [<arquivo_log2> ...] [-errors-out path]")
		os.Exit(1)
	}

	// allow multiple input files; process each and aggregate into stats
	stats := Stats{
		Durations:                 []int{},
		TimeoutDurations:          []int{},
		RTTValues:                 []int{},
		ConsultaDurations:         []int{},
		SuccessCountsByPeriod:     map[string]int{},
		SuccessDurationsByPeriod:  map[string][]int{},
		ConsultaCountsByPeriod:    map[string]int{},
		ConsultaDurationsByPeriod: map[string][]int{},
		TotalErrors:               0,
		ErrorsByPeriod:            map[string]int{},
	}

	// Expressões regulares
	successRe := regexp.MustCompile(`\[DIAG\] SendInquireAccessData - SUCCESS after (\d+) ms`)
	timeoutRe := regexp.MustCompile(`\[DIAG\] SendInquireAccessData - TIMEOUT after (\d+) ms`)
	retryRe := regexp.MustCompile(`\[CRITICAL-RETRY\] Timeout na tentativa`)
	rttRe := regexp.MustCompile(`\[RTT\] Equipamento \d+ - (?:PostJsonAsync|Flurl HTTP Duration): (\d+) ms`)
	biomRe := regexp.MustCompile(`Coleta de biometria`)
	registroRe := regexp.MustCompile(`Coleta de registro`)
	// finalDurationRe is defined at package scope and used via parseFinalDuration

	// regex to capture leading timestamp like: 2025-10-28 10:11:51,326
	timeRe := regexp.MustCompile(`^(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2},\d{3})`)

	errorRe := regexp.MustCompile(`\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2},\d{3} ERROR`) // line contains ERROR after timestamp
	filesProcessed := 0

	for _, path := range inputs {
		f, err := os.Open(path)
		if err != nil {
			fmt.Printf("Erro ao abrir arquivo '%s': %v\n", path, err)
			continue
		}
		filesProcessed++

		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := scanner.Text()

			var lineTime time.Time
			if m := timeRe.FindStringSubmatch(line); m != nil {
				if t, err := time.Parse("2006-01-02 15:04:05,000", m[1]); err == nil {
					lineTime = t
				}
			}

			// SUCCESS
			if matches := successRe.FindStringSubmatch(line); matches != nil {
				duration, _ := strconv.Atoi(matches[1])
				stats.TotalSuccess++
				stats.Durations = append(stats.Durations, duration)

				// group by period if we have a timestamp
				if !lineTime.IsZero() {
					p := periodOf(lineTime)
					stats.SuccessCountsByPeriod[p]++
					stats.SuccessDurationsByPeriod[p] = append(stats.SuccessDurationsByPeriod[p], duration)
				}

				if duration >= 1000 {
					stats.Above1000ms++
				}
				if duration >= 2000 {
					stats.Above2000ms++
				}
				if duration >= 3000 {
					stats.Above3000ms++
				}
				if duration >= 4000 {
					stats.Above4000ms++
				}
				if duration >= 5000 {
					stats.Above5000ms++
				}
				if duration >= 6000 {
					stats.Above6000ms++
				}
				if duration >= 7000 {
					stats.Above7000ms++
				}
			}

			// TIMEOUT
			if matches := timeoutRe.FindStringSubmatch(line); matches != nil {
				duration, _ := strconv.Atoi(matches[1])
				stats.TotalTimeout++
				stats.TimeoutDurations = append(stats.TimeoutDurations, duration)
			}

			// ERROR lines
			if errorRe.MatchString(line) {
				stats.TotalErrors++
				stats.ErrorsLines = append(stats.ErrorsLines, line)
				if !lineTime.IsZero() {
					p := periodOf(lineTime)
					stats.ErrorsByPeriod[p]++
				}
			}

			// RETRY
			if retryRe.MatchString(line) {
				stats.TotalRetries++
			}

			// Coleta de biometria / registro
			if biomRe.MatchString(line) {
				stats.TotalColetaBiometria++
			}
			if registroRe.MatchString(line) {
				stats.TotalColetaRegistro++
			}

			// RTT values
			if matches := rttRe.FindStringSubmatch(line); matches != nil {
				rtt, _ := strconv.Atoi(matches[1])
				stats.RTTValues = append(stats.RTTValues, rtt)
			}

			// Duração total da consulta (linha final)
			if d, ok := parseFinalDuration(line); ok {
				duration := d
				stats.TotalConsultas++
				stats.ConsultaDurations = append(stats.ConsultaDurations, duration)

				if !lineTime.IsZero() {
					p := periodOf(lineTime)
					stats.ConsultaCountsByPeriod[p]++
					stats.ConsultaDurationsByPeriod[p] = append(stats.ConsultaDurationsByPeriod[p], duration)
				}

				if duration >= 0 && duration <= 999 {
					stats.ConsultaAbove0Til999ms++
				}
				if duration >= 1000 {
					stats.ConsultaAbove1000ms++
				}
				if duration >= 2000 {
					stats.ConsultaAbove2000ms++
				}
				if duration >= 3000 {
					stats.ConsultaAbove3000ms++
				}
				if duration >= 4000 {
					stats.ConsultaAbove4000ms++
				}
				if duration >= 5000 {
					stats.ConsultaAbove5000ms++
				}
				if duration >= 6000 {
					stats.ConsultaAbove6000ms++
				}
				if duration >= 7000 {
					stats.ConsultaAbove7000ms++
				}
			}
		}

		if err := scanner.Err(); err != nil {
			fmt.Printf("Erro ao ler arquivo '%s': %v\n", path, err)
		}
		f.Close()
	}

	printReport(stats)

	// if requested, write raw error lines to file
	if *errorsOut != "" {
		if err := os.WriteFile(*errorsOut, []byte(strings.Join(stats.ErrorsLines, "\n")), 0644); err != nil {
			fmt.Printf("Erro ao escrever arquivo de erros '%s': %v\n", *errorsOut, err)
		} else {
			fmt.Printf("Arquivo de erros salvo em: %s\n", *errorsOut)
		}
	}
}

func printReport(stats Stats) {
	fmt.Println("=" + strings.Repeat("=", 70))
	fmt.Println("  RELATÓRIO DE ANÁLISE - SendInquireAccessData")
	fmt.Println("=" + strings.Repeat("=", 70))
	fmt.Println()

	// Agrupamento por período do dia
	fmt.Println("🕒 AGRUPAMENTO POR PERÍODO DO DIA")
	fmt.Println(strings.Repeat("-", 71))
	periods := []string{"Madrugada", "Manhã", "Tarde", "Noite"}
	for _, p := range periods {
		sc := stats.SuccessCountsByPeriod[p]
		sd := stats.SuccessDurationsByPeriod[p]
		cc := stats.ConsultaCountsByPeriod[p]
		cd := stats.ConsultaDurationsByPeriod[p]

		avgSuccess := 0.0
		p95Success := 0
		p99Success := 0
		if len(sd) > 0 {
			// sort before percentile calculation
			sort.Ints(sd)
			avgSuccess = average(sd)
			p95Success = percentile(sd, 95)
			p99Success = percentile(sd, 99)
		}

		avgConsulta := 0.0
		p95Consulta := 0
		p99Consulta := 0
		if len(cd) > 0 {
			sort.Ints(cd)
			avgConsulta = average(cd)
			p95Consulta = percentile(cd, 95)
			p99Consulta = percentile(cd, 99)
		}

		// determine severity based on P95 thresholds
		sevSuccess := severityFor(p95Success)
		sevConsulta := severityFor(p95Consulta)
		// pick worst severity
		displaySev := sevSuccess
		if severityLevel(sevConsulta) > severityLevel(displaySev) {
			displaySev = sevConsulta
		}

		header := fmt.Sprintf("  %s:", p)
		if displaySev != "" {
			header = colorize(header+" ["+displaySev+"]", displaySev)
		}
		fmt.Println(header)
		fmt.Printf("    Success - count: %d, avg: %.2fms, P95: %dms, P99: %dms\n", sc, avgSuccess, p95Success, p99Success)
		fmt.Printf("    Consulta - count: %d, avg: %.2fms, P95: %dms, P99: %dms\n", cc, avgConsulta, p95Consulta, p99Consulta)
		// Errors by period
		ec := stats.ErrorsByPeriod[p]
		fmt.Printf("    Errors - count: %d\n", ec)
		fmt.Println()
	}

	// Estatísticas gerais
	fmt.Println("📊 ESTATÍSTICAS GERAIS")
	fmt.Println(strings.Repeat("-", 71))
	fmt.Printf("  Total de operações com SUCCESS: %d\n", stats.TotalSuccess)
	fmt.Printf("  Total de operações com TIMEOUT: %d\n", stats.TotalTimeout)
	fmt.Printf("  Total de tentativas de RETRY:   %d\n", stats.TotalRetries)
	fmt.Printf("  Total de consultas com SUCESSO: %d\n", stats.TotalConsultas)
	fmt.Printf("  Total de linhas com ERROR: %d\n", stats.TotalErrors)
	fmt.Printf("  Total Coleta de biometria: %d\n", stats.TotalColetaBiometria)
	fmt.Printf("  Total Coleta de registro: %d\n", stats.TotalColetaRegistro)
	totalOps := stats.TotalSuccess + stats.TotalTimeout
	if totalOps > 0 {
		successRate := float64(stats.TotalSuccess) / float64(totalOps) * 100
		fmt.Printf("  Taxa de sucesso:                 %.2f%%\n", successRate)
	}
	fmt.Println()

	// Distribuição por tempo (SUCCESS)
	// fmt.Println("⏱️  DISTRIBUIÇÃO DE TEMPO (SUCCESS)")
	// fmt.Println(strings.Repeat("-", 71))
	// fmt.Printf("  Operações >= 1000ms: %d (%.2f%%)\n", stats.Above1000ms, percentage(stats.Above1000ms, stats.TotalSuccess))
	// fmt.Printf("  Operações >= 2000ms: %d (%.2f%%)\n", stats.Above2000ms, percentage(stats.Above2000ms, stats.TotalSuccess))
	// fmt.Printf("  Operações >= 3000ms: %d (%.2f%%)\n", stats.Above3000ms, percentage(stats.Above3000ms, stats.TotalSuccess))
	// fmt.Printf("  Operações >= 4000ms: %d (%.2f%%)\n", stats.Above4000ms, percentage(stats.Above4000ms, stats.TotalSuccess))
	// fmt.Printf("  Operações >= 5000ms: %d (%.2f%%)\n", stats.Above5000ms, percentage(stats.Above5000ms, stats.TotalSuccess))
	// fmt.Printf("  Operações >= 6000ms: %d (%.2f%%)\n", stats.Above6000ms, percentage(stats.Above6000ms, stats.TotalSuccess))
	// fmt.Printf("  Operações >= 7000ms: %d (%.2f%%)\n", stats.Above7000ms, percentage(stats.Above7000ms, stats.TotalSuccess))
	// fmt.Println()

	// Estatísticas de duração (SUCCESS)
	if len(stats.Durations) > 0 {
		sort.Ints(stats.Durations)
		fmt.Println("📈 ESTATÍSTICAS DE DURAÇÃO (SUCCESS)")
		fmt.Println(strings.Repeat("-", 71))
		fmt.Printf("  Mínimo:    %dms\n", stats.Durations[0])
		fmt.Printf("  Máximo:    %dms\n", stats.Durations[len(stats.Durations)-1])
		fmt.Printf("  Média:     %.2fms\n", average(stats.Durations))
		fmt.Printf("  Mediana:   %dms\n", median(stats.Durations))
		fmt.Printf("  P95:       %dms\n", percentile(stats.Durations, 95))
		fmt.Printf("  P99:       %dms\n", percentile(stats.Durations, 99))
		fmt.Println()
	}

	// Estatísticas de timeout
	if len(stats.TimeoutDurations) > 0 {
		sort.Ints(stats.TimeoutDurations)
		fmt.Println("⚠️  ESTATÍSTICAS DE TIMEOUT")
		fmt.Println(strings.Repeat("-", 71))
		fmt.Printf("  Mínimo:    %dms\n", stats.TimeoutDurations[0])
		fmt.Printf("  Máximo:    %dms\n", stats.TimeoutDurations[len(stats.TimeoutDurations)-1])
		fmt.Printf("  Média:     %.2fms\n", average(stats.TimeoutDurations))
		fmt.Println()
	}

	// Estatísticas de RTT
	if len(stats.RTTValues) > 0 {
		sort.Ints(stats.RTTValues)
		fmt.Println("🌐 ESTATÍSTICAS DE RTT (Round Trip Time)")
		fmt.Println(strings.Repeat("-", 71))
		fmt.Printf("  Total de medições: %d\n", len(stats.RTTValues))
		fmt.Printf("  Mínimo:    %dms\n", stats.RTTValues[0])
		fmt.Printf("  Máximo:    %dms\n", stats.RTTValues[len(stats.RTTValues)-1])
		fmt.Printf("  Média:     %.2fms\n", average(stats.RTTValues))
		fmt.Printf("  Mediana:   %dms\n", median(stats.RTTValues))
		fmt.Println()
	}

	// (Consulta totals are reported later together with distribution.)

	// Distribuição em faixas
	fmt.Println("📊 DISTRIBUIÇÃO POR FAIXA DE TEMPO (SUCCESS)")
	fmt.Println(strings.Repeat("-", 71))
	ranges := []struct {
		min, max int
		label    string
	}{
		{0, 100, "0-100ms"},
		{100, 200, "100-200ms"},
		{200, 500, "200-500ms"},
		{500, 1000, "500-1000ms"},
		{1000, 2000, "1000-2000ms"},
		{2000, 5000, "2000-5000ms"},
		{5000, 10000, "5000ms+"},
	}

	for _, r := range ranges {
		count := countInRange(stats.Durations, r.min, r.max)
		bar := strings.Repeat("█", count*50/max(stats.TotalSuccess, 1))
		fmt.Printf("  %-12s: %4d %s\n", r.label, count, bar)
	}

	fmt.Println()

	// Estatísticas de duração TOTAL das consultas
	if len(stats.ConsultaDurations) > 0 {
		sort.Ints(stats.ConsultaDurations)
		fmt.Println("🔍 DURAÇÃO TOTAL DAS CONSULTAS (incluindo retries)")
		fmt.Println(strings.Repeat("-", 71))
		fmt.Printf("  Total de consultas:  %d\n", stats.TotalConsultas)
		fmt.Printf("  Consultas <  1000ms: %d (%.2f%%)\n", stats.ConsultaAbove0Til999ms, percentage(stats.ConsultaAbove0Til999ms, stats.TotalConsultas))
		fmt.Printf("  Consultas >= 1000ms: %d (%.2f%%)\n", stats.ConsultaAbove1000ms, percentage(stats.ConsultaAbove1000ms, stats.TotalConsultas))
		fmt.Printf("  Consultas >= 2000ms: %d (%.2f%%)\n", stats.ConsultaAbove2000ms, percentage(stats.ConsultaAbove2000ms, stats.TotalConsultas))
		fmt.Printf("  Consultas >= 3000ms: %d (%.2f%%)\n", stats.ConsultaAbove3000ms, percentage(stats.ConsultaAbove3000ms, stats.TotalConsultas))
		fmt.Printf("  Consultas >= 4000ms: %d (%.2f%%)\n", stats.ConsultaAbove4000ms, percentage(stats.ConsultaAbove4000ms, stats.TotalConsultas))
		fmt.Printf("  Consultas >= 5000ms: %d (%.2f%%)\n", stats.ConsultaAbove5000ms, percentage(stats.ConsultaAbove5000ms, stats.TotalConsultas))
		fmt.Printf("  Consultas >= 6000ms: %d (%.2f%%)\n", stats.ConsultaAbove6000ms, percentage(stats.ConsultaAbove6000ms, stats.TotalConsultas))
		fmt.Printf("  Consultas >= 7000ms: %d (%.2f%%)\n", stats.ConsultaAbove7000ms, percentage(stats.ConsultaAbove7000ms, stats.TotalConsultas))
		fmt.Println()
		fmt.Printf("  Mínimo:    %dms\n", stats.ConsultaDurations[0])
		fmt.Printf("  Máximo:    %dms\n", stats.ConsultaDurations[len(stats.ConsultaDurations)-1])
		fmt.Printf("  Média:     %.2fms\n", average(stats.ConsultaDurations))
		fmt.Printf("  Mediana:   %dms\n", median(stats.ConsultaDurations))
		fmt.Printf("  P95:       %dms\n", percentile(stats.ConsultaDurations, 95))
		fmt.Printf("  P99:       %dms\n", percentile(stats.ConsultaDurations, 99))
		fmt.Println()

		// Distribuição em faixas para consultas totais
		fmt.Println("📊 DISTRIBUIÇÃO POR FAIXA (CONSULTAS TOTAIS)")
		fmt.Println(strings.Repeat("-", 71))

		ranges := []struct {
			min, max int
			label    string
		}{
			{0, 999, "0-1000ms"},
			{1000, 2000, "1000-2000ms"},
			{2000, 3000, "2000-3000ms"},
			{3000, 1_000_000_000, "3000ms+"}, // large upper bound for "open" range
		}

		for _, r := range ranges {
			count := countInRange(stats.ConsultaDurations, r.min, r.max)
			barLen := count * 50 / max(stats.TotalConsultas, 1)
			if barLen < 0 {
				barLen = 0
			}
			bar := strings.Repeat("█", barLen)
			fmt.Printf("  %-12s: %4d %s\n", r.label, count, bar)
		}
		fmt.Println()
	}

	fmt.Println("=" + strings.Repeat("=", 70))
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// parseFinalDuration extracts the integer milliseconds from a final-duration line.
// Returns (duration, true) if matched, otherwise (0, false).
func parseFinalDuration(line string) (int, bool) {
	if matches := finalDurationRe.FindStringSubmatch(line); matches != nil {
		d, err := strconv.Atoi(matches[1])
		if err == nil {
			return d, true
		}
	}
	return 0, false
}

// periodOf maps a time to a period label: Madrugada (00-05), Manhã (06-11), Tarde (12-17), Noite (18-23)
func periodOf(t time.Time) string {
	h := t.Hour()
	switch {
	case h >= 0 && h <= 5:
		return "Madrugada"
	case h >= 6 && h <= 11:
		return "Manhã"
	case h >= 12 && h <= 17:
		return "Tarde"
	default:
		return "Noite"
	}
}

func percentage(value, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(value) / float64(total) * 100
}

func average(values []int) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0
	for _, v := range values {
		sum += v
	}
	return float64(sum) / float64(len(values))
}

func median(sortedValues []int) int {
	n := len(sortedValues)
	if n == 0 {
		return 0
	}
	if n%2 == 0 {
		return (sortedValues[n/2-1] + sortedValues[n/2]) / 2
	}
	return sortedValues[n/2]
}

func percentile(sortedValues []int, p int) int {
	if len(sortedValues) == 0 {
		return 0
	}
	index := int(float64(len(sortedValues)) * float64(p) / 100.0)
	if index >= len(sortedValues) {
		index = len(sortedValues) - 1
	}
	return sortedValues[index]
}

func countInRange(values []int, min, max int) int {
	count := 0
	for _, v := range values {
		if v >= min && (max == 10000 || v < max) {
			count++
		}
	}
	return count
}

// severityFor returns a string label based on P95 thresholds.
// Thresholds:
//   - CRITICAL: P95 >= 1000ms
//   - WARNING:  P95 >= 500ms
//   - "": OK/none
func severityFor(p95 int) string {
	if p95 >= 1000 {
		return "CRITICAL"
	}
	if p95 >= 500 {
		return "WARNING"
	}
	return ""
}

// severityLevel maps severity label to an int for comparison
func severityLevel(s string) int {
	switch s {
	case "CRITICAL":
		return 2
	case "WARNING":
		return 1
	default:
		return 0
	}
}

// colorize wraps a message in ANSI color codes for the given severity.
func colorize(msg, severity string) string {
	switch severity {
	case "CRITICAL":
		return "\u001b[31m" + msg + "\u001b[0m" // red
	case "WARNING":
		return "\u001b[33m" + msg + "\u001b[0m" // yellow
	default:
		return msg
	}
}
