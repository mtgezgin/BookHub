package database

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

// TestInvalidInput: yalnız Postgres'in "veri istisnası" sınıfı (SQLSTATE 22xxx) istemcinin hatası
// sayılır; handler bunu 400'e çevirir. Koşulun üç parçası ayrı ayrı denenir: hata bir Postgres hatası
// olmalı, kod tam beş karakter olmalı, kod "22" ile başlamalı.
func TestInvalidInput(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"geçersiz bayt dizisi", &pgconn.PgError{Code: "22021"}, true},
		{"metinde NUL", &pgconn.PgError{Code: "22P05"}, true},
		{"sarılmış hata", fmt.Errorf("sorgu: %w", &pgconn.PgError{Code: "22003"}), true},
		{"başka sınıf (benzersizlik ihlali)", &pgconn.PgError{Code: "23505"}, false},
		{"22 ile bitiyor ama başlamıyor", &pgconn.PgError{Code: "57022"}, false},
		{"kod kısa", &pgconn.PgError{Code: "22"}, false},
		{"kod uzun", &pgconn.PgError{Code: "220210"}, false},
		{"kod boş", &pgconn.PgError{}, false},
		{"Postgres hatası değil", errors.New("22021"), false},
		{"hata yok", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := InvalidInput(tt.err); got != tt.want {
				t.Errorf("InvalidInput(%v) = %v, istenen %v", tt.err, got, tt.want)
			}
		})
	}
}
