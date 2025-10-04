import { useEffect, useState } from 'react';
import Image from 'next/image';

interface SplashScreenProps {
  onComplete: () => void;
  duration?: number; // Durée en millisecondes
}

const SplashScreen: React.FC<SplashScreenProps> = ({ 
  onComplete, 
  duration = 2000 
}) => {
  const [fadeOut, setFadeOut] = useState(false);

  useEffect(() => {
    // Premier timer pour démarrer le fade-out
    const timer1 = setTimeout(() => {
      setFadeOut(true);
    }, duration - 1000); // Commence le fade-out 500ms avant la fin

    // Deuxième timer pour terminer complètement
    const timer2 = setTimeout(() => {
      onComplete();
    }, duration);

    return () => {
      clearTimeout(timer1);
      clearTimeout(timer2);
    };
  }, [duration, onComplete]);

  return (
    <div 
      className={`fixed inset-0 z-50 bg-white transition-opacity duration-500 ${
        fadeOut ? 'opacity-0' : 'opacity-100'
      }`}
      style={{
        position: 'fixed',
        top: 0,
        left: 0,
        width: '100vw',
        height: '100vh',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        backgroundColor: 'white',
        zIndex: 9999
      }}
    >
      <div style={{ textAlign: 'center' }}>
        <Image
          src="/assets/logo/logo-full-login.png" 
          alt="WanoFans"
          width={350}
          height={117}
          priority
          style={{ 
            maxWidth: '90vw', 
            height: 'auto',
            display: 'block',
            margin: '0 auto'
          }}
        />
      </div>
    </div>
  );
};

export default SplashScreen;
