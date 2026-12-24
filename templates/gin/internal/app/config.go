package app

import "errors"

// Config berisi setelan khusus aplikasi ini (TTL, interval worker, ukuran batch).
// Setelan bersama (HTTP, DB, log) ada di core/config.
type Config struct {
	// Contoh:
	// ReservationTTL time.Duration
}

// LoadConfig membaca setelan aplikasi dari env.
// Semua error dikumpulkan sekaligus, sama seperti core/config.Load.
func LoadConfig() (Config, error) {
	var c Config
	var errs []error

	// Contoh:
	// var err error
	// c.ReservationTTL, err = config.Duration("RESERVATION_TTL", 24*time.Hour)
	// if err != nil {
	//      errs = append(errs, err)
	// }

	return c, errors.Join(errs...)
}
