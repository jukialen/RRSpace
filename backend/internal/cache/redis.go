package cache

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/redis/go-redis/v9"
	"rrspace/backend/internal/config"
)

type RedisClient struct {
	client *redis.Client
}

func NewRedisClient(cfg *config.Config) *RedisClient {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr(),
		Password: "",
		DB:       0,
	})
	return &RedisClient{client: client}
}

func (rc *RedisClient) Get(key string) (string, error) {
	return rc.client.Get(rc.ctx(), key).Result()
}

func (rc *RedisClient) Set(key, value string, ttl int) error {
	return rc.client.Set(rc.ctx(), key, value, time.Duration(ttl)*time.Second).Err()
}

func (rc *RedisClient) Del(key string) error {
	return rc.client.Del(rc.ctx(), key).Err()
}

// SetNX — atomowo ustawia klucz, jeśli nie istnieje. Zwraca true, gdy
// klucz został ustawiony (czyli "lock" został zdobyty).
func (rc *RedisClient) SetNX(key, value string, ttl int) (bool, error) {
	return rc.client.SetNX(rc.ctx(), key, value, time.Duration(ttl)*time.Second).Result()
}

// Incr — atomowo inkrementuje licznik.
func (rc *RedisClient) Incr(key string) (int64, error) {
	return rc.client.Incr(rc.ctx(), key).Result()
}

// Expire — ustawia TTL (w sekundach) na istniejącym kluczu.
func (rc *RedisClient) Expire(key string, ttl int) error {
	return rc.client.Expire(rc.ctx(), key, time.Duration(ttl)*time.Second).Err()
}

// IncrExpire — inkrementuje licznik i przy pierwszym użyciu w oknie
// (wynik == 1) ustawia TTL. Podstawa prostego rate limiting (fixed window).
func (rc *RedisClient) IncrExpire(key string, ttl int) (int64, error) {
	n, err := rc.client.Incr(rc.ctx(), key).Result()
	if err != nil {
		return 0, err
	}
	if n == 1 {
		_ = rc.client.Expire(rc.ctx(), key, time.Duration(ttl)*time.Second).Err()
	}
	return n, nil
}

// DelByPattern — usuwa wszystkie klucze pasujące do wzorca
// (np. "slots:res_1:*"). Uwaga: KEYS jest kosztowny w dużych bazach;
// ok przy umiarkowanym wolumenie.
func (rc *RedisClient) DelByPattern(pattern string) error {
	keys, err := rc.client.Keys(rc.ctx(), pattern).Result()
	if err != nil || len(keys) == 0 {
		return err
	}
	return rc.client.Del(rc.ctx(), keys...).Err()
}

// GetOrLoad — read-through cache: zwraca wartość z Redisa, a przy miss
// ładuje ją przez loader, cache'uje z TTL i zwraca. Loader tylko przy miss.
func (rc *RedisClient) GetOrLoad(key string, ttl int, loader func() (string, error)) (string, error) {
	if v, err := rc.Get(key); err == nil {
		return v, nil
	}
	v, err := loader()
	if err != nil {
		return "", err
	}
	_ = rc.Set(key, v, ttl)
	return v, nil
}

// Lock — prosty rozproszony lock oparty o SET NX z TTL. Zwraca funkcję
// unlock() oraz ok=true, gdy lock został zdobyty. Unlock usuwa klucz tylko,
// jeśli wciąż należy do nas (chroni przed usunięciem locka innego żądania).
func (rc *RedisClient) Lock(key string, ttl int) (unlock func(), ok bool, err error) {
	token := randomToken()
	locked, err := rc.client.SetNX(rc.ctx(), key, token, time.Duration(ttl)*time.Second).Result()
	if err != nil {
		return nil, false, err
	}
	if !locked {
		return nil, false, nil
	}
	unlock = func() {
		script := `if redis.call('get', KEYS[1]) == ARGV[1] then return redis.call('del', KEYS[1]) else return 0 end`
		_, _ = rc.client.Eval(rc.ctx(), script, []string{key}, token).Result()
	}
	return unlock, true, nil
}

func (rc *RedisClient) Close() error {
	return rc.client.Close()
}

func (rc *RedisClient) ctx() context.Context {
	return context.Background()
}

func randomToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
