package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"time"
)

// scenario choise is in this oreder: to many requests? -> hang? -> does not exists. So each next scenario has less chance to occur
// the values for probability is in percents
const (
	tooManyRequestsProb = 10
	hangProb            = 10
	doesNotExistProb    = 10
	totalFleetIds       = 13 // better when prime

)

var (
	ErrInvalidUnitId error         = errors.New("invalid fleet id")
	ErrUnitNotFound  error         = errors.New("unit not found")
	hangTimeout      time.Duration = 20 * time.Second
)

type (
	unit struct {
		Unit   string         `json:"unit"`
		Fleet  string         `json:"fleet"`
		Ts     int64          `json:"timestamp"`
		Params map[string]any `json:"params"`
	}
)

func main() {
	port := 3000
	if len(os.Args) > 1 {
		for i, v := range os.Args {
			if i == 0 {
				continue
			}
			p, err := strconv.Atoi(v)
			if err == nil && p > 0 && p <= 65535 {
				port = p
				break
			}
		}
	}

	ServeHttp(port)
}

func ServeHttp(port int) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /units/{unit_id}", serveUnitData)

	log.Printf("server is listening on port %d...\n", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), mux); err != nil {
		log.Panic("failed to start server")
	}
}

func serveUnitData(w http.ResponseWriter, req *http.Request) {
	reqId := time.Now().UnixMilli()
	log.Printf("%d > new request\n", reqId)
	unitId := req.PathValue("unit_id")
	if unitId == "" {
		log.Printf("%d > empty unit id request\n", reqId)
		http.Error(w, "not found", http.StatusNotFound)
	}
	log.Printf("%d > request for unit %s\n", reqId, unitId)

	if rand.Intn(100) < tooManyRequestsProb {
		log.Printf("%d > too many requests response\n", reqId)
		http.Error(w, "too many requests", http.StatusTooManyRequests)
		return
	}

	if rand.Intn(100) < hangProb {
		log.Printf("%d > hang\n", reqId)
		timer := time.NewTimer(hangTimeout)
		defer timer.Stop()

		select {
		case <-timer.C:
		case <-req.Context().Done():
			return
		}
	}

	log.Printf("%d > generating unit\n", reqId)
	unit, err := getRandUnit(unitId)
	switch err {
	case nil:
		// pass
	case ErrInvalidUnitId:
		log.Printf("%d > invalid unit id\n", reqId)
		http.Error(w, "invalid unit id", http.StatusBadRequest)
		return
	case ErrUnitNotFound:
		log.Printf("%d > unit not found\n", reqId)
		http.Error(w, "unit not found", http.StatusNotFound)
		return
	default:
		log.Printf("%d > %s\n", reqId, err)
		http.Error(w, "internal service error", http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(unit); err != nil {
		log.Printf("%d > %s\n", reqId, err)
		http.Error(w, "internal service error", http.StatusInternalServerError)
	}

}

func getRandUnit(unitId string) (unit, error) {
	if rand.Intn(100) < doesNotExistProb {
		return unit{}, ErrUnitNotFound
	}
	fleetId, err := mapFeetId(unitId)
	if err != nil {
		return unit{}, err
	}

	ts := time.Now().UnixMilli()

	params := map[string]any{
		"can_engine_rpm":     rand.Intn(1000) + 1200, // 1200 - 2200
		"can_fuel_level_pct": rand.Float32() * 100.0,
		"can_odometer_m":     rand.Intn(10000000),
		"io_ignition":        rand.Intn(1) > 0, // 50% to be true
		"tacho_driver_id":    fmt.Sprintf("RU%010d", rand.Intn(9999999999)),
	}

	return unit{
		Unit:   unitId,
		Fleet:  fleetId,
		Ts:     ts,
		Params: params,
	}, nil
}

// mapFeetId function returns persistent fleet id for a given unit id, so fleet id does not change randomly between requests
func mapFeetId(unitId string) (string, error) {
	re := regexp.MustCompile(`\d+`)
	unitNumberBArr := re.Find([]byte(unitId))
	if unitNumberBArr == nil || len(unitNumberBArr) == 0 {
		return "", ErrInvalidUnitId
	}
	unitIdNum, err := strconv.Atoi(string(unitNumberBArr))
	if err != nil {
		return "", err
	}

	// simple modulo by prime should be ok since I whant to have a collisions
	return fmt.Sprintf("f-%04d", unitIdNum%totalFleetIds), nil
}
