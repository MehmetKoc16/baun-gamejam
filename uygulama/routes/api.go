package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
)

// API şu an kamuya açık uç sunmaz. Şablondan gelen /api/version ucu çerçeve sürümünü
// açıkladığı için kaldırıldı (ASVS V14.3.3, Faz 6b güvenlik incelemesi).
func API(route *routing.Router, cfg *config.Config) {}
