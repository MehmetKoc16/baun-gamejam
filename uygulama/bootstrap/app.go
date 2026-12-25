package bootstrap

import (
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	var trustedProxies []string
	var gameSandboxHost string
	var reverbHost, reverbScheme, reverbPort string

	return laravel.Options{
		Configure: func(cfg *config.Config, env *config.Env) {
			cfg.Session.Driver = "gamejam"
			cfg.Session.Connection = ""
			cfg.Session.Encrypt = true
			cfg.Session.HTTPOnly = true
			trustedProxies = env.List("TRUSTED_PROXIES")
			gameSandboxHost = strings.TrimSpace(env.String("GAME_SANDBOX_HOST", ""))
			if env.String("BROADCAST_CONNECTION", "discard") == "reverb" {
				reverbHost = strings.TrimSpace(env.String("REVERB_HOST", ""))
				reverbScheme = env.String("REVERB_SCHEME", "https")
				reverbPort = env.String("REVERB_PORT", "")
			}
		},
		Register: func(app *laravel.Registrar) error {
			app.Mailer("log", services.PrivateMailLog{})
			app.SessionStore("gamejam", services.SessionStore{})
			databaseQueue := app.Config().Queue.Connections["database"]
			app.QueueConnection(services.IdentityQueue, queue.Connection{
				Driver: queue.NewDatabaseDriver(nil, databaseQueue.Table),
				Queue:  databaseQueue.Queue,
			})
			return nil
		},
		Users:  []laravel.UserProvider{laravel.Users[models.User](models.ActiveUsers{})},
		Errors: web.Errors{DontFlash: []string{"token", "current_password"}},
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Bare:     routes.GameSandbox(&gameSandboxHost),
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			if len(trustedProxies) > 0 {
				m.Proxies = trustedProxies
			}

			m.Web.Append(yeniGuvenlikBasliklari(cfg, gameSandboxHost, reverbHost, reverbScheme, reverbPort))
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	// nil harita JSON'da {} olur ve istemcide "girişli" sayılır; misafir için null gönder.
	var user any
	nav, err := services.Navigation(r, models.CurrentUser(r))
	if err != nil {
		return nil, err
	}
	eventNav, err := services.EventNavigation(r, r.URL.Path)
	if err != nil {
		return nil, err
	}
	if auth.ID(r) != "" {
		current := models.CurrentUser(r)
		canManageEvents, err := auth.Can(r, models.ManageEvents)
		if err != nil {
			return nil, err
		}
		unread, err := services.UnreadNotificationCount(r, current.ID)
		if err != nil {
			return nil, err
		}
		teamURL, err := services.CurrentTeamURL(r, current.ID)
		if err != nil {
			return nil, err
		}
		user = inertia.Props{"name": current.Name, "is_system_admin": current.IsSystemAdmin, "can_manage_events": canManageEvents,
			"unread_notifications": unread, "team_url": teamURL}
	}
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"user":   user,
		"nav":    nav,
		// Yönetilen etkinliğin sol menüsü; başka sayfada null.
		"event_nav": eventNav,
	}, nil
}
