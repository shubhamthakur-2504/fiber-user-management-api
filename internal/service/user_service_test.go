package service

import (
    "testing"
    "time"
)

func TestCalculateAgeAt(t *testing.T) {
    tests := []struct {
        name string
        dob  time.Time
        now  time.Time
        want int
    }{
        {"birthday today", time.Date(2000, 6, 15, 0, 0, 0, 0, time.UTC), time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC), 26},
        {"birthday tomorrow", time.Date(2000, 6, 16, 0, 0, 0, 0, time.UTC), time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC), 25},
        {"birthday passed", time.Date(2000, 6, 14, 0, 0, 0, 0, time.UTC), time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC), 26},
        {"leap year dob before non-leap bday", time.Date(2004, 2, 29, 0, 0, 0, 0, time.UTC), time.Date(2021, 2, 28, 0, 0, 0, 0, time.UTC), 16},
        {"newborn", time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC), time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC), 0},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := calculateAgeAt(tt.dob, tt.now)
            if got != tt.want {
                t.Fatalf("calculateAgeAt(%v, %v) = %d; want %d", tt.dob, tt.now, got, tt.want)
            }
        })
    }
}
