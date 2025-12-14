'use client';

import { createContext, useContext, useEffect, useState, ReactNode } from 'react';
import { useRouter, usePathname } from 'next/navigation';

interface User {
    id: string;
    name: string;
    email: string;
    role: string;
}

interface AuthContextType {
    user: User | null;
    loading: boolean;
    login: (userData: User) => void;
    logout: () => void;
    refreshUser: () => Promise<void>;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export function AuthProvider({ children }: { children: ReactNode }) {
    const [user, setUser] = useState<User | null>(null);
    const [loading, setLoading] = useState(true);
    const router = useRouter();
    const pathname = usePathname();

    // Function to fetch current user from backend (verifies cookie)
    const refreshUser = async () => {
        try {
            // NOTE: credentials: 'include' sends the cookie to the backend
            const res = await fetch('http://localhost:8080/auth/me', {
                credentials: 'include',
            });

            if (res.ok) {
                const userData = await res.json();
                setUser(userData);
            } else {
                setUser(null);
            }
        } catch (err) {
            setUser(null);
        } finally {
            setLoading(false);
        }
    };

    // Check auth status on initial load
    useEffect(() => {
        refreshUser();
    }, []);

    // Protect Routes: Redirect to login if not authenticated
    useEffect(() => {
        if (!loading && !user) {
            const publicRoutes = ['/login', '/register', '/']; // Allow landing page
            if (!publicRoutes.includes(pathname)) {
                // router.push('/login');
            }
        }
    }, [user, loading, pathname, router]);

    const login = (userData: User) => {
        setUser(userData);
        router.push('/dashboard');
    };

    const logout = async () => {
        try {
            await fetch('http://localhost:8080/auth/logout', { method: 'POST', credentials: 'include' });
            setUser(null);
            router.push('/login');
        } catch (error) {
            console.error('Logout failed', error);
        }
    };

    return (
        <AuthContext.Provider value={{ user, loading, login, logout, refreshUser }}>
            {children}
        </AuthContext.Provider>
    );
}

export const useAuth = () => {
    const context = useContext(AuthContext);
    if (context === undefined) {
        throw new Error('useAuth must be used within an AuthProvider');
    }
    return context;
};
