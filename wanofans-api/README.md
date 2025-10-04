# WanoFans API

Backend microservices pour la plateforme WanoFans - Une plateforme de contenu premium adaptée au marché africain.

## 🏗️ Architecture

Le backend utilise une architecture microservices avec les composants suivants :

- **API Gateway** (Port 8080) - Point d'entrée principal, routage et authentification
- **User Service** (Port 8081) - Gestion des utilisateurs, profils et KYC
- **Payment Service** (Port 8082) - Gestion des paiements et transactions
- **Content Service** (Port 8083) - Gestion du contenu et médias
- **Notification Service** (Port 8084) - Notifications push et email

## 🛠️ Stack Technique

- **Langage** : Go 1.21+
- **Framework Web** : Gin (API Gateway) + Fiber (Services)
- **Base de données** : MongoDB + Redis
- **Authentification** : JWT
- **Stockage** : S3-compatible (Wasabi)
- **Notifications** : FCM / OneSignal

## 🚀 Installation

1. **Cloner le repository**
```bash
git clone https://github.com/wanofans/wanofans-api.git
cd wanofans-api
```

2. **Installer les dépendances**
```bash
make install
```

3. **Configuration**
```bash
cp .env.example .env
# Éditer le fichier .env avec vos configurations
```

4. **Démarrer les services**
```bash
# API Gateway
make run-gateway

# Ou tous les services individuellement
make run-user
make run-payment
make run-content
make run-notification
```

## 📁 Structure du Projet

```
wanofans-api/
├── cmd/                    # Points d'entrée des microservices
│   ├── api-gateway/       # Gateway principal
│   ├── user-service/      # Service utilisateurs
│   ├── payment-service/   # Service paiements
│   ├── content-service/   # Service contenu
│   └── notification-service/ # Service notifications
├── internal/              # Code interne partagé
│   ├── models/           # Modèles de données
│   ├── middleware/       # Middlewares
│   └── utils/           # Utilitaires
├── pkg/                  # Packages publics
│   ├── database/        # Connexions DB
│   ├── auth/           # Authentification
│   └── payment/        # Abstraction paiements
├── go.mod              # Dépendances Go
├── Makefile           # Commandes de build
└── README.md         # Documentation
```

## 🔧 Commandes Disponibles

```bash
make help              # Affiche toutes les commandes
make install           # Installe les dépendances
make build            # Compile tous les services
make test             # Lance les tests
make test-coverage    # Tests avec couverture
make clean            # Nettoie les builds
make fmt              # Formate le code
make lint             # Lance le linter
```

## 🌍 Paiements Supportés

- **Mobile Money** : Orange Money, Moov, MTN
- **Cartes bancaires** : Visa, Mastercard
- **Crypto** : USDT, BTC (Phase 2)

### Providers intégrés :
- Flutterwave (principal)
- CinetPay (Côte d'Ivoire)

## 🔐 Authentification

- JWT avec expiration configurable
- OTP par email/SMS
- Blacklist Redis pour les tokens révoqués
- Rate limiting par IP

## 📊 Base de Données

### Collections MongoDB :
- `users` - Utilisateurs et créateurs
- `subscriptions` - Abonnements
- `posts` - Contenu créé
- `transactions` - Historique paiements
- `media` - Métadonnées des fichiers

### Cache Redis :
- Sessions JWT
- Stats en temps réel
- Cache des requêtes fréquentes

## 🚀 Déploiement

### Development
```bash
make dev  # Hot reload avec Air
```

### Production
```bash
make docker-build
make docker-run
```

## 📝 API Documentation

La documentation complète de l'API sera disponible sur :
- Swagger UI : `http://localhost:8080/docs`
- Postman Collection : `./docs/postman/`

## 🧪 Tests

```bash
make test              # Tests unitaires
make test-coverage     # Avec couverture
```

## 🔒 Sécurité

- Validation des entrées
- Rate limiting
- CORS configuré
- Chiffrement des données sensibles
- Audit logs

## 🌐 Internationalisation

Langues supportées :
- Français (fr)
- Anglais (en)

Devises supportées :
- XOF (Franc CFA Ouest)
- XAF (Franc CFA Central)
- GHS (Cedi ghanéen)
- NGN (Naira nigérian)
- USD (Dollar américain)

## 📞 Support

Pour toute question ou problème :
- Email : dev@wanofans.com
- Documentation : https://docs.wanofans.com

## 📄 Licence

Propriétaire - WanoFans © 2024
