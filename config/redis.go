package config

// RedisConfig hanya placeholder, belum digunakan.
// Nanti bisa diisi dengan inisialisasi redis.NewClient() dari go-redis/v9
type RedisConfig struct {
    URL string
}

// InitRedis stub (belum aktif)
func InitRedis(url string) (*RedisConfig, error) {
    // Redis belum diaktifkan, jadi kita kembalikan nil saja
    // Nanti bisa diisi dengan logika koneksi redis
    return &RedisConfig{URL: url}, nil
}


// func InitRedis(url string) (*redis.Client, error) {
//     opt, err := redis.ParseURL(url)
//     if err != nil {
//         return nil, err
//     }
//     client := redis.NewClient(opt)
//     if err := client.Ping(context.Background()).Err(); err != nil {
//         return nil, err
//     }
//     return client, nil
// }

