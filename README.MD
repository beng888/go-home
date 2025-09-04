## Start

```bash
git clone https://github.com/beng888/go-home
cd go-home
make dev
```

Your app is now running at [http://localhost:7331](http://localhost:7331)

## Commands

```bash
make dev          # Start development server
make templ        # Watch templ files
make server       # Run server only
```

## Documentation

Visit [templui.io/docs](https://templui.io/docs) for component documentation.

## Folder Structure:

my-app/
├── main.go # Application entry point
│
│    
├── internal/
│   ├── handlers/           # HTTP handlers
│   │   ├── auth.go
│   │   ├── home.go
│   │   └── user.go
│   ├── middleware/         # HTTP middleware
│   │   ├── auth.go
│   │   └── logging.go
│   ├── models/             # Data models/entities
│   │   ├── user.go
│   │   └── post.go
│   ├── services/           # Business logic
│   │   ├── auth_service.go
│   │   └── user_service.go
│   ├── storage/            # Database layer
│   │   ├── database.go
│   │   ├── user_repo.go
│   │   └── post_repo.go
│   └── utils/              # Utilities/helpers
│       ├── validation.go
│       └── context.go
├── ui/
│   ├── components/         # Reusable templ components
│   │   ├── base.templ
│   │   ├── header.templ
│   │   └── footer.templ
│   ├── pages/              # Page-level templates
│   │   ├── home.templ
│   │   ├── auth/
│   │   │   ├── login.templ
│   │   │   └── register.templ
│   │   └── dashboard/
│   │       ├── index.templ
│   │       └── settings.templ
│   ├── layouts/            # Layout templates
│   │    ├── default.templ
│   │    └── auth.templ
│   │ 
│   └── modules/            # Modules templates
│        ├── navbar.templ
│        └── themeswitcher.templ
├── assets/
│   ├── css/
│   │   ├── input.css       # Tailwind input
│   │   └── output.css      # Generated CSS
│   ├── js/
│   │   └── main.js         # Custom JavaScript
│   └── images/             # Static images
├── static/                 # Static files served directly
│   ├── favicon.ico
│   ├── robots.txt
│   └── downloads/
├── migrations/             # Database migrations
│   └── 001_init.sql
├── config/                 # Configuration files
│   └── config.yaml
├── pkg/                    # Public packages (if needed)
│   └── utils/              # Shared utilities
├── scripts/                # Deployment/build scripts
├── tmp/                    # Temporary files (build artifacts)
├── go.mod
├── go.sum
├── Makefile
├── tailwind.config.js
└── Dockerfile