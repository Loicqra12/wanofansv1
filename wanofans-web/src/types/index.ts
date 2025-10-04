// Types de base pour WanoFans
import { ReactNode } from 'react';

export interface User {
  id: string;
  email: string;
  username: string;
  firstName?: string;
  lastName?: string;
  avatar?: string;
  role: 'fan' | 'creator' | 'admin';
  isVerified: boolean;
  kycStatus: 'pending' | 'approved' | 'rejected' | 'not_submitted';
  createdAt: string;
  updatedAt: string;
}

export interface Creator extends User {
  role: 'creator';
  bio?: string;
  coverImage?: string;
  subscriptionPrice: number;
  currency: Currency;
  totalSubscribers: number;
  totalEarnings: number;
  isLive: boolean;
  categories: string[];
  socialLinks?: {
    twitter?: string;
    instagram?: string;
    tiktok?: string;
  };
}

export interface Subscription {
  id: string;
  fanId: string;
  creatorId: string;
  status: 'active' | 'cancelled' | 'expired';
  startDate: string;
  endDate: string;
  amount: number;
  currency: Currency;
  autoRenew: boolean;
}

export interface Post {
  id: string;
  creatorId: string;
  title?: string;
  content: string;
  mediaUrls: string[];
  mediaTypes: MediaType[];
  isLocked: boolean;
  price?: number;
  currency?: Currency;
  likesCount: number;
  commentsCount: number;
  createdAt: string;
  updatedAt: string;
}

export interface Transaction {
  id: string;
  userId: string;
  type: 'subscription' | 'tip' | 'ppv' | 'withdrawal';
  amount: number;
  currency: Currency;
  status: 'pending' | 'completed' | 'failed' | 'cancelled';
  paymentMethod: PaymentMethod;
  createdAt: string;
  metadata?: Record<string, any>;
}

export interface Notification {
  id: string;
  userId: string;
  type: 'subscription' | 'tip' | 'post' | 'message' | 'system';
  title: string;
  message: string;
  isRead: boolean;
  actionUrl?: string;
  createdAt: string;
}

export interface Message {
  id: string;
  senderId: string;
  receiverId: string;
  content: string;
  mediaUrl?: string;
  isRead: boolean;
  createdAt: string;
}

// Types utilitaires
export type Currency = 'XOF' | 'XAF' | 'GHS' | 'NGN' | 'CDF' | 'ZAR' | 'USD';

export type MediaType = 'image' | 'video' | 'audio';

export type PaymentMethod = 'mobile_money' | 'card' | 'crypto' | 'bank_transfer';

export type Language = 'fr' | 'en';

export type Theme = 'light' | 'dark' | 'system';

// Types pour les formulaires
export interface LoginForm {
  email: string;
  password: string;
}

export interface RegisterForm {
  email: string;
  username: string;
  password: string;
  confirmPassword: string;
  role: 'fan' | 'creator';
  acceptTerms: boolean;
}

export interface ProfileForm {
  firstName?: string;
  lastName?: string;
  bio?: string;
  avatar?: File;
  coverImage?: File;
}

export interface CreatorSettingsForm extends ProfileForm {
  subscriptionPrice: number;
  currency: Currency;
  categories: string[];
  socialLinks?: {
    twitter?: string;
    instagram?: string;
    tiktok?: string;
  };
}

// Types pour les réponses API
export interface ApiResponse<T = any> {
  success: boolean;
  data?: T;
  message?: string;
  errors?: Record<string, string[]>;
}

export interface PaginatedResponse<T> {
  data: T[];
  pagination: {
    currentPage: number;
    totalPages: number;
    totalItems: number;
    itemsPerPage: number;
  };
}

// Types pour les contextes React
export interface AuthContextType {
  user: User | null;
  isLoading: boolean;
  isAuthenticated: boolean;
  login: (credentials: LoginForm) => Promise<void>;
  register: (data: RegisterForm) => Promise<void>;
  logout: () => void;
  updateProfile: (data: ProfileForm) => Promise<void>;
}

export interface AppContextType {
  language: Language;
  theme: Theme;
  currency: Currency;
  setLanguage: (lang: Language) => void;
  setTheme: (theme: Theme) => void;
  setCurrency: (currency: Currency) => void;
}

// Types pour les hooks
export interface UseApiOptions {
  enabled?: boolean;
  refetchOnWindowFocus?: boolean;
  retry?: number;
}

export interface UseInfiniteScrollOptions {
  threshold?: number;
  rootMargin?: string;
}

// Types pour les composants
export interface ButtonProps {
  variant?: 'primary' | 'secondary' | 'accent' | 'outline' | 'ghost';
  size?: 'sm' | 'md' | 'lg';
  loading?: boolean;
  disabled?: boolean;
  fullWidth?: boolean;
  children: ReactNode;
  onClick?: () => void;
  type?: 'button' | 'submit' | 'reset';
  className?: string;
}

export interface ModalProps {
  isOpen: boolean;
  onClose: () => void;
  title?: string;
  children: ReactNode;
  size?: 'sm' | 'md' | 'lg' | 'xl';
  closeOnOverlayClick?: boolean;
}

export interface InputProps {
  label?: string;
  placeholder?: string;
  type?: 'text' | 'email' | 'password' | 'number' | 'tel';
  value: string;
  onChange: (value: string) => void;
  error?: string;
  disabled?: boolean;
  required?: boolean;
  className?: string;
}
