import { useState, useEffect } from 'react';
import type { AppProps } from 'next/app';
import '@/styles/globals.css';
import SplashScreen from '@/components/SplashScreen';

export default function App({ Component, pageProps }: AppProps) {
  const [loading, setLoading] = useState(true);
  
  // Simuler le chargement initial de l'application
  useEffect(() => {
    // Vous pouvez ajouter ici des vérifications d'authentification, chargement de données, etc.
    const timer = setTimeout(() => {
      setLoading(false);
    }, 2000); // Affiche le splash screen pendant 2 secondes
    
    return () => clearTimeout(timer);
  }, []);
  
  if (loading) {
    return <SplashScreen onComplete={() => setLoading(false)} />;
  }
  
  return <Component {...pageProps} />;
}
