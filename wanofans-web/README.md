# WanoFans Web Application

Application web Next.js pour la plateforme WanoFans - Interface créateurs et fans.

## 🚨 Installation Requise

**IMPORTANT** : Les erreurs TypeScript actuelles sont normales car les dépendances ne sont pas encore installées.

### Prérequis

1. **Node.js** (version 18+)
   - Télécharger depuis : https://nodejs.org/
   - Vérifier l'installation : `node --version`

2. **npm** (inclus avec Node.js)
   - Vérifier l'installation : `npm --version`

### Installation

```bash
# 1. Installer les dépendances
npm install

# 2. Lancer en mode développement
npm run dev

# 3. Ouvrir http://localhost:3000
```

## 🎨 Design System

### Couleurs WanoFans
- **Primary** : Violet royal (#5F259F)
- **Secondary** : Or doré (#F5C542)  
- **Accent** : Orange doux (#F28C28)

### Polices
- **Principal** : Poppins
- **Display** : Montserrat
- **Body** : Nunito

## 📁 Structure du Projet

```
src/
├── components/     # Composants React réutilisables
├── pages/         # Pages Next.js (routing automatique)
├── styles/        # Styles CSS et Tailwind
├── types/         # Types TypeScript
├── utils/         # Fonctions utilitaires
├── hooks/         # Hooks React personnalisés
├── context/       # Contextes React (état global)
└── services/      # Services API
```

## 🔧 Scripts Disponibles

```bash
npm run dev          # Mode développement
npm run build        # Build production
npm run start        # Serveur production
npm run lint         # Vérification du code
npm run type-check   # Vérification TypeScript
npm test             # Tests unitaires
```

## 🌍 Fonctionnalités

### MVP (Version 1.0)
- ✅ Page d'accueil avec hero section
- ✅ Design system complet (couleurs, composants)
- ✅ Configuration TypeScript
- ✅ Configuration Tailwind CSS
- ✅ Configuration PWA
- 🔄 Authentification (email/OTP)
- 🔄 Interface créateur
- 🔄 Interface fan
- 🔄 Système d'abonnements
- 🔄 Gestion des médias
- 🔄 Notifications push

### Phase 2
- 🔄 Live streaming
- 🔄 Messagerie payante
- 🔄 Codes promo
- 🔄 Système de parrainage

## 🔐 Authentification

- JWT avec refresh tokens
- OTP par email/SMS
- Rôles : fan, creator, admin
- KYC manuel via dashboard admin

## 💳 Paiements

### Providers supportés
- **Flutterwave** : Mobile Money, cartes
- **CinetPay** : Mobile Money local (CI)
- **Crypto** : Phase 2

### Devises
- XOF (Franc CFA Ouest)
- XAF (Franc CFA Central)
- GHS (Cedi ghanéen)
- NGN (Naira nigérian)
- USD (Dollar américain)

## 📱 PWA (Progressive Web App)

L'application est configurée comme PWA :
- Installation sur mobile
- Mode hors ligne
- Notifications push
- Performance optimisée

## 🚀 Déploiement

### Staging
```bash
npm run build
# Déploiement sur staging.wanofans.com
```

### Production
```bash
npm run build
# Déploiement sur wanofans.com
```

## 🧪 Tests

```bash
npm test              # Tests unitaires
npm run test:watch    # Mode watch
npm run test:coverage # Avec couverture
```

## 📊 Performance

- Lighthouse Score cible : 90+
- Core Web Vitals optimisés
- Images optimisées (WebP/AVIF)
- Code splitting automatique

## 🔧 Configuration

### Variables d'environnement

Créer un fichier `.env.local` :

```bash
NEXT_PUBLIC_API_URL=http://localhost:8080
NEXT_PUBLIC_APP_NAME=WanoFans
NEXT_PUBLIC_APP_VERSION=1.0.0
NEXT_PUBLIC_ENVIRONMENT=development
```

## 🐛 Résolution des Erreurs TypeScript

Si vous voyez des erreurs comme "Cannot find module 'next'" :

1. Vérifiez que Node.js est installé : `node --version`
2. Installez les dépendances : `npm install`
3. Redémarrez votre éditeur de code
4. Lancez le projet : `npm run dev`

## 📞 Support

- Email : dev@wanofans.com
- Documentation : https://docs.wanofans.com

## 📄 Licence

Propriétaire - WanoFans © 2024
