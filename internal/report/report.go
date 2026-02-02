package report

import (
	"fmt"
	"io"
	"sort"

	"github.com/repoadf/desafio-stress-test/internal/runner"
)

func Print(w io.Writer, res runner.Result) {
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "========== RELATÓRIO DO STRESS TEST ==========")
	fmt.Fprintf(w, "Tempo total:            %s\n", res.TotalTime.Round(1e6))
	fmt.Fprintf(w, "Total de requests:      %d\n", res.TotalRequests)

	ok := res.StatusCounts[200]
	fmt.Fprintf(w, "Requests com HTTP 200:  %d\n", ok)

	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Distribuição de status HTTP:")

	codes := make([]int, 0, len(res.StatusCounts))
	for code := range res.StatusCounts {
		codes = append(codes, code)
	}
	sort.Ints(codes)

	for _, code := range codes {
		label := statusLabel(code)
		fmt.Fprintf(w, "  %d (%s): %d\n", code, label, res.StatusCounts[code])
	}
	fmt.Fprintln(w, "===============================================")
}

func statusLabel(code int) string {
	switch code {
	case 0:
		return "erro de conexão/timeout"
	case 200:
		return "OK"
	case 201:
		return "Created"
	case 204:
		return "No Content"
	case 301:
		return "Moved Permanently"
	case 302:
		return "Found"
	case 400:
		return "Bad Request"
	case 401:
		return "Unauthorized"
	case 403:
		return "Forbidden"
	case 404:
		return "Not Found"
	case 405:
		return "Method Not Allowed"
	case 429:
		return "Too Many Requests"
	case 500:
		return "Internal Server Error"
	case 502:
		return "Bad Gateway"
	case 503:
		return "Service Unavailable"
	case 504:
		return "Gateway Timeout"
	default:
		return "outro"
	}
}
