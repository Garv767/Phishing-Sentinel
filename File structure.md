```
📁 Phishing-Sentinel
├── 📁 api                          # Go / Gin API gateway
│   ├── 📁 cmd
│   │   ├── main.go                 # Server, routing, auth, CORS, handlers
│   │   └── types.go                # ML client + request/response structs + anomaly mapping
│   ├── 📁 internal
│   │   ├── db.go                   # GORM + Supabase PostgreSQL init
│   │   └── model.go                # User and ScanLog models
│   ├── .env.example
│   ├── go.mod
│   └── go.sum
├── 📁 dashboard                    # React / Vite web dashboard
│   ├── 📁 public
│   │   ├── _redirects
│   │   └── 📁 assets/phishingSentinelLogo.png
│   ├── 📁 src
│   │   ├── 📁 components
│   │   │   ├── 📁 Demo/Demo.jsx     # No-login interactive demo
│   │   │   ├── ErrorAlert.jsx
│   │   │   └── ThemeToggle.jsx
│   │   ├── 📁 pages
│   │   │   ├── 📁 Dashboard         # Threat log & statistics
│   │   │   └── 📁 Login             # Auth + token sync to extension
│   │   ├── App.jsx
│   │   ├── config.js
│   │   ├── index.css
│   │   └── main.jsx
│   ├── .env.example
│   ├── index.html
│   ├── package.json
│   ├── postcss.config.mjs
│   ├── tailwind.config.js
│   └── vite.config.js
├── 📁 extension                    # Manifest V3 Chrome extension
│   ├── 📁 images                   # 16/32/48/128 icons
│   ├── 📁 src
│   │   ├── 📁 background/index.js   # Service worker (token sync, network)
│   │   ├── 📁 content/index.js      # DOM feature extraction + block overlay
│   │   └── 📁 popup                 # Extension popup UI (index.html, index.js)
│   └── manifest.json
├── 📁 ml-service                   # Python / FastAPI inference engine
│   ├── 📁 models                   # Serialized model + scaler artifacts (.pkl)
│   ├── 📁 src
│   │   ├── main.py                 # FastAPI /analyze + /health
│   │   ├── preprocess.py           # 16-feature extraction pipeline
│   │   └── train.py                # Model training script (CLI)
│   ├── extracted_features.csv      # Extracted training features (v1)
│   ├── extracted_features_v2.csv   # Extracted training features (v2, current)
│   ├── requirements.txt
│   └── dev_req.txt
├── 📁 docs
│   └── cmd                         # Setup guide
├── BUSINESS.md                     # Productization / go-to-market notes
├── PRIVACY.md                      # Data-flow & privacy posture
├── ERRORS.md                       # Standardized error-code directory
├── README.md
└── todo.txt
```
