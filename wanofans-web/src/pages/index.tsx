import { NextPage } from 'next';
import Head from 'next/head';
import Link from 'next/link';

const HomePage: NextPage = () => {
  return (
    <>
      <Head>
        <title>WanoFans - Plateforme de contenu premium pour l'Afrique</title>
        <meta 
          name="description" 
          content="Découvrez WanoFans, la plateforme de contenu premium adaptée au marché africain. Connectez-vous avec vos créateurs préférés." 
        />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <link rel="icon" href="/favicon.ico" />
      </Head>

      <main className="min-h-screen bg-gradient-to-br from-primary-50 to-white">
        {/* Hero Section */}
        <section className="container-custom section-padding">
          <div className="text-center max-w-4xl mx-auto">
            {/* Logo temporaire */}
            <div className="mb-8">
              <div className="inline-flex items-center justify-center w-20 h-20 bg-gradient-primary rounded-2xl mb-6">
                <span className="text-3xl font-bold text-white">W</span>
              </div>
              <h1 className="text-5xl lg:text-6xl font-bold text-gray-900 mb-6">
                Bienvenue sur{' '}
                <span className="bg-gradient-to-r from-primary-600 to-accent-400 bg-clip-text text-transparent">
                  WanoFans
                </span>
              </h1>
            </div>

            <p className="text-xl text-gray-600 mb-8 leading-relaxed">
              La première plateforme de contenu premium conçue spécialement pour l'Afrique. 
              Connectez-vous avec vos créateurs préférés et découvrez du contenu exclusif.
            </p>

            {/* CTA Buttons */}
            <div className="flex flex-col sm:flex-row gap-4 justify-center mb-12">
              <Link href="/auth/login" className="btn-primary text-lg px-8 py-4">
                Commencer maintenant
              </Link>
              <Link href="/auth/login" className="btn-outline text-lg px-8 py-4">
                Découvrir les créateurs
              </Link>
            </div>

            {/* Features Grid */}
            <div className="grid md:grid-cols-3 gap-8 mt-16">
              <div className="card text-center">
                <div className="w-12 h-12 bg-primary-100 rounded-lg flex items-center justify-center mx-auto mb-4">
                  <svg className="w-6 h-6 text-primary-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
                  </svg>
                </div>
                <h3 className="text-xl font-semibold text-gray-900 mb-2">
                  Contenu Premium
                </h3>
                <p className="text-gray-600">
                  Accédez à du contenu exclusif de vos créateurs préférés
                </p>
              </div>

              <div className="card text-center">
                <div className="w-12 h-12 bg-secondary-100 rounded-lg flex items-center justify-center mx-auto mb-4">
                  <svg className="w-6 h-6 text-secondary-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M17 9V7a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2m2 4h10a2 2 0 002-2v-6a2 2 0 00-2-2H9a2 2 0 00-2 2v6a2 2 0 002 2zm7-5a2 2 0 11-4 0 2 2 0 014 0z" />
                  </svg>
                </div>
                <h3 className="text-xl font-semibold text-gray-900 mb-2">
                  Paiements Locaux
                </h3>
                <p className="text-gray-600">
                  Mobile Money, cartes bancaires et crypto-monnaies supportés
                </p>
              </div>

              <div className="card text-center">
                <div className="w-12 h-12 bg-accent-100 rounded-lg flex items-center justify-center mx-auto mb-4">
                  <svg className="w-6 h-6 text-accent-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15 10l4.553-2.276A1 1 0 0121 8.618v6.764a1 1 0 01-1.447.894L15 14M5 18h8a2 2 0 002-2V8a2 2 0 00-2-2H5a2 2 0 00-2 2v8a2 2 0 002 2z" />
                  </svg>
                </div>
                <h3 className="text-xl font-semibold text-gray-900 mb-2">
                  Live Streaming
                </h3>
                <p className="text-gray-600">
                  Interactions en temps réel avec vos créateurs favoris
                </p>
              </div>
            </div>
          </div>
        </section>

        {/* Stats Section */}
        <section className="bg-white py-16">
          <div className="container-custom">
            <div className="grid grid-cols-2 md:grid-cols-4 gap-8 text-center">
              <div>
                <div className="text-3xl font-bold text-primary-600 mb-2">1K+</div>
                <div className="text-gray-600">Créateurs</div>
              </div>
              <div>
                <div className="text-3xl font-bold text-secondary-600 mb-2">10K+</div>
                <div className="text-gray-600">Fans</div>
              </div>
              <div>
                <div className="text-3xl font-bold text-accent-600 mb-2">5</div>
                <div className="text-gray-600">Pays</div>
              </div>
              <div>
                <div className="text-3xl font-bold text-primary-600 mb-2">24/7</div>
                <div className="text-gray-600">Support</div>
              </div>
            </div>
          </div>
        </section>
      </main>

      {/* Footer temporaire */}
      <footer className="bg-gray-900 text-white py-8">
        <div className="container-custom text-center">
          <p>&copy; 2024 WanoFans. Tous droits réservés.</p>
          <p className="text-gray-400 mt-2">
            Plateforme en développement - Version MVP
          </p>
        </div>
      </footer>
    </>
  );
};

export default HomePage;
