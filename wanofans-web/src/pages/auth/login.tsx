import { useState } from 'react';
import Head from 'next/head';
import Image from 'next/image';
import Link from 'next/link';

export default function Login() {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [isLogin, setIsLogin] = useState(true);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    // À implémenter : logique d'authentification
    console.log('Tentative de connexion avec:', { email, password });
  };

  return (
    <>
      <Head>
        <title>{isLogin ? 'Connexion' : 'Inscription'} | WanoFans</title>
        <meta name="description" content="Connectez-vous à votre compte WanoFans ou créez un nouveau compte pour découvrir le contenu exclusif de vos créateurs africains préférés." />
      </Head>

      <div className="flex min-h-screen bg-gray-50">
        {/* Colonne gauche - Bannière */}
        <div className="hidden lg:flex lg:w-1/2 relative bg-gradient-to-br from-primary-700 to-primary-900 text-white">
          <div className="absolute inset-0 bg-pattern opacity-10" />
          
          <div className="relative z-10 flex flex-col justify-between w-full p-12">
            {/* Logo en haut */}
            <div className="flex items-center mb-12">
              <Image 
                src="/assets/logo/logo-full-login.png"
                alt="WanoFans" 
                width={180} 
                height={60}
                className="h-12 w-auto"
              />
            </div>
            
            {/* Contenu principal */}
            <div className="my-auto">
              <h1 className="text-4xl font-bold mb-8">
                {isLogin 
                  ? 'Bienvenue sur WanoFans'
                  : 'Rejoignez la communauté WanoFans'
                }
              </h1>
              
              <p className="text-xl mb-6">
                {isLogin 
                  ? 'Connectez-vous pour retrouver vos créateurs préférés et découvrir du contenu exclusif.'
                  : 'Inscrivez-vous pour soutenir vos créateurs africains préférés et accéder à du contenu premium.'
                }
              </p>
              
              <div className="flex flex-col gap-6 mt-12">
                <div className="flex items-center">
                  <div className="p-2 bg-white/20 rounded-full mr-4">
                    <svg className="w-6 h-6" fill="currentColor" viewBox="0 0 20 20">
                      <path d="M10 12a2 2 0 100-4 2 2 0 000 4z" />
                      <path fillRule="evenodd" d="M.458 10C1.732 5.943 5.522 3 10 3s8.268 2.943 9.542 7c-1.274 4.057-5.064 7-9.542 7S1.732 14.057.458 10zM14 10a4 4 0 11-8 0 4 4 0 018 0z" clipRule="evenodd" />
                    </svg>
                  </div>
                  <p>Contenu exclusif de créateurs africains</p>
                </div>
                
                <div className="flex items-center">
                  <div className="p-2 bg-white/20 rounded-full mr-4">
                    <svg className="w-6 h-6" fill="currentColor" viewBox="0 0 20 20">
                      <path fillRule="evenodd" d="M4 4a2 2 0 00-2 2v4a2 2 0 002 2V6h10a2 2 0 00-2-2H4zm2 6a2 2 0 012-2h8a2 2 0 012 2v4a2 2 0 01-2 2H8a2 2 0 01-2-2v-4zm6 4a2 2 0 100-4 2 2 0 000 4z" clipRule="evenodd" />
                    </svg>
                  </div>
                  <p>Paiements adaptés au marché africain</p>
                </div>
                
                <div className="flex items-center">
                  <div className="p-2 bg-white/20 rounded-full mr-4">
                    <svg className="w-6 h-6" fill="currentColor" viewBox="0 0 20 20">
                      <path d="M2 5a2 2 0 012-2h7a2 2 0 012 2v4a2 2 0 01-2 2H9l-3 3v-3H4a2 2 0 01-2-2V5z" />
                      <path d="M15 7v2a4 4 0 01-4 4H9.828l-1.766 1.767c.28.149.599.233.938.233h2l3 3v-3h2a2 2 0 002-2V9a2 2 0 00-2-2h-1z" />
                    </svg>
                  </div>
                  <p>Messagerie directe avec les créateurs</p>
                </div>
              </div>
            </div>
            
            {/* Footer */}
            <div className="text-sm opacity-75">
              © {new Date().getFullYear()} WanoFans. Tous droits réservés.
            </div>
          </div>
        </div>
        
        {/* Colonne droite - Formulaire */}
        <div className="w-full lg:w-1/2 flex items-center justify-center p-6 sm:p-12">
          <div className="w-full max-w-md">
            {/* Logo mobile uniquement */}
            <div className="flex justify-center mb-8 lg:hidden">
              <Image
                src="/assets/logo/logo-full-login.png"
                alt="WanoFans"
                width={180}
                height={60}
              />
            </div>
            
            <div className="text-center mb-10">
              <h2 className="text-3xl font-bold text-gray-900">
                {isLogin ? 'Connectez-vous' : 'Créez votre compte'}
              </h2>
              <p className="mt-2 text-gray-600">
                {isLogin 
                  ? 'Entrez vos identifiants pour accéder à votre compte'
                  : 'Quelques informations pour commencer votre expérience'
                }
              </p>
            </div>
            
            <form onSubmit={handleSubmit}>
              {/* Email */}
              <div className="mb-6">
                <label htmlFor="email" className="block text-sm font-medium text-gray-700 mb-1">
                  Adresse email
                </label>
                <input
                  id="email"
                  type="email"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  className="w-full px-4 py-3 rounded-lg border border-gray-300 focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
                  placeholder="exemple@email.com"
                  required
                />
              </div>
              
              {/* Mot de passe */}
              <div className="mb-6">
                <div className="flex justify-between mb-1">
                  <label htmlFor="password" className="block text-sm font-medium text-gray-700">
                    Mot de passe
                  </label>
                  {isLogin && (
                    <Link href="/auth/reset-password" className="text-sm text-primary-600 hover:text-primary-800">
                      Mot de passe oublié ?
                    </Link>
                  )}
                </div>
                <div className="relative">
                  <input
                    id="password"
                    type={showPassword ? "text" : "password"}
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                    className="w-full px-4 py-3 rounded-lg border border-gray-300 focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
                    placeholder="••••••••"
                    required
                  />
                  <button
                    type="button"
                    className="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500"
                    onClick={() => setShowPassword(!showPassword)}
                  >
                    {showPassword ? (
                      <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M13.875 18.825A10.05 10.05 0 0112 19c-4.478 0-8.268-2.943-9.543-7a9.97 9.97 0 011.563-3.029m5.858.908a3 3 0 114.243 4.243M9.878 9.878l4.242 4.242M9.88 9.88l-3.29-3.29m7.532 7.532l3.29 3.29M3 3l3.59 3.59m0 0A9.953 9.953 0 0112 5c4.478 0 8.268 2.943 9.543 7a10.025 10.025 0 01-4.132 5.411m0 0L21 21" />
                      </svg>
                    ) : (
                      <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                      </svg>
                    )}
                  </button>
                </div>
              </div>
              
              {/* Bouton de connexion */}
              <button
                type="submit"
                className="w-full py-3 px-4 bg-gradient-to-r from-primary-600 to-primary-700 text-white font-medium rounded-lg hover:from-primary-700 hover:to-primary-800 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 shadow-lg transition-all"
              >
                {isLogin ? 'Se connecter' : "S'inscrire"}
              </button>
            </form>
            
            {/* Séparateur */}
            <div className="flex items-center my-8">
              <hr className="flex-grow border-gray-300" />
              <span className="px-4 text-sm text-gray-500">ou</span>
              <hr className="flex-grow border-gray-300" />
            </div>
            
            {/* Boutons alternatifs */}
            <div className="space-y-4">
              <button
                type="button"
                className="w-full flex items-center justify-center py-3 px-4 bg-[#1DA1F2] text-white font-medium rounded-lg hover:bg-[#1a91da] transition-colors"
              >
                <svg className="w-5 h-5 mr-2" fill="currentColor" viewBox="0 0 24 24">
                  <path d="M23.953 4.57a10 10 0 01-2.825.775 4.958 4.958 0 002.163-2.723 10.054 10.054 0 01-3.127 1.184 4.92 4.92 0 00-8.384 4.482C7.69 8.095 4.067 6.13 1.64 3.162a4.822 4.822 0 00-.666 2.475c0 1.71.87 3.213 2.188 4.096a4.904 4.904 0 01-2.228-.616v.06a4.923 4.923 0 003.946 4.827 4.996 4.996 0 01-2.212.085 4.936 4.936 0 004.604 3.417 9.867 9.867 0 01-6.102 2.105c-.39 0-.779-.023-1.17-.067a13.995 13.995 0 007.557 2.209c9.053 0 13.998-7.496 13.998-13.985 0-.21 0-.42-.015-.63A9.935 9.935 0 0024 4.59z" />
                </svg>
                Se connecter avec X
              </button>
              
              <button
                type="button"
                className="w-full flex items-center justify-center py-3 px-4 bg-white text-gray-700 font-medium rounded-lg border border-gray-300 hover:bg-gray-50 transition-colors"
              >
                <svg className="w-5 h-5 mr-2" viewBox="0 0 24 24">
                  <path
                    fill="#4285F4"
                    d="M12 5c1.6168 0 3.1013.5558 4.27 1.4857l3.3425-3.3426A11.8685 11.8685 0 0 0 12 0C7.3924 0 3.3967 2.6817 1.3858 6.6144l3.9046 3.0357C6.2302 6.6397 8.8823 5 12 5Z"
                  />
                  <path
                    fill="#34A853"
                    d="M23.49 12.275c0-.8513-.0707-1.4656-.2226-2.1035H12v4.6182h6.4767c-.13 1.4656-.8298 2.7797-1.9016 3.5243l3.8339 2.9765C22.8292 19.143 23.49 15.9215 23.49 12.275Z"
                  />
                  <path
                    fill="#FBBC05"
                    d="M5.2904 14.3323a7.6207 7.6207 0 0 1-.4247-2.4917c0-.867.1531-1.707.4247-2.4917L1.3858 6.6143C.5053 8.216 0 10.0427 0 12.0001c0 1.9574.5052 3.7841 1.3858 5.3574l3.9046-3.0252Z"
                  />
                  <path
                    fill="#EA4335"
                    d="M12 24c3.3247 0 6.1092-1.0919 8.1455-2.9765l-3.8339-2.9765c-1.062.7446-2.4257 1.1561-4.3116 1.1561-3.1177 0-5.7698-1.6397-6.7143-4.5708L1.3858 17.645C3.3967 21.5776 7.3924 24 12 24Z"
                  />
                </svg>
                Se connecter avec Google
              </button>
              
              <button
                type="button"
                className="w-full flex items-center justify-center py-3 px-4 bg-accent-600 text-white font-medium rounded-lg hover:bg-accent-700 transition-colors"
              >
                <svg className="w-5 h-5 mr-2" fill="currentColor" viewBox="0 0 20 20">
                  <path d="M17.293 13.293A8 8 0 016.707 2.707a8.001 8.001 0 1010.586 10.586z" />
                </svg>
                Connexion par code OTP
              </button>
            </div>
            
            {/* Switch entre connexion et inscription */}
            <div className="text-center mt-8">
              <p className="text-sm text-gray-600">
                {isLogin ? "Vous n'avez pas de compte ?" : "Vous avez déjà un compte ?"}
                <button
                  type="button"
                  className="ml-1 text-primary-600 hover:text-primary-800 font-medium"
                  onClick={() => setIsLogin(!isLogin)}
                >
                  {isLogin ? "S'inscrire" : "Se connecter"}
                </button>
              </p>
            </div>
            
            {/* Conditions d'utilisation */}
            <div className="text-center mt-8 text-xs text-gray-500">
              <p>
                En vous connectant, vous acceptez nos{' '}
                <Link href="/legal/terms" className="text-primary-600 hover:underline">
                  Conditions d'utilisation
                </Link>{' '}
                et notre{' '}
                <Link href="/legal/privacy" className="text-primary-600 hover:underline">
                  Politique de confidentialité
                </Link>
                .
              </p>
              <p className="mt-2">
                Vous confirmez également avoir au moins 18 ans.
              </p>
            </div>
          </div>
        </div>
      </div>
    </>
  );
}
