const API_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';
const API_TIMEOUT = 30000; // 30 seconds

interface ApiOptions {
  method?: string;
  body?: unknown;
  token?: string;
  timeout?: number;
}

// Generate a unique idempotency key (UUID v4)
function generateIdempotencyKey(): string {
  // Use crypto.randomUUID() if available (modern browsers)
  if (typeof crypto !== 'undefined' && crypto.randomUUID) {
    return crypto.randomUUID();
  }

  // Fallback: Generate a UUID v4 manually
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, function(c) {
    const r = Math.random() * 16 | 0;
    const v = c === 'x' ? r : (r & 0x3 | 0x8);
    return v.toString(16);
  });
}

// Custom error class with status code
export class ApiError extends Error {
  status: number;

  constructor(message: string, status: number) {
    super(message);
    this.status = status;
    this.name = 'ApiError';
  }
}

async function apiRequest<T>(endpoint: string, options: ApiOptions = {}): Promise<T> {
  const { method = 'GET', body, token, timeout = API_TIMEOUT } = options;

  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
  };

  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  // Create an AbortController for timeout
  const controller = new AbortController();
  const timeoutId = setTimeout(() => controller.abort(), timeout);

  try {
    const response = await fetch(`${API_URL}${endpoint}`, {
      method,
      headers,
      body: body ? JSON.stringify(body) : undefined,
      signal: controller.signal,
      credentials: 'include', // Send cookies with requests
    });

    clearTimeout(timeoutId);

    // Handle empty response
    const text = await response.text();
    const data = text ? JSON.parse(text) : {};

    if (!response.ok) {
      throw new ApiError(data.error || 'An error occurred', response.status);
    }

    return data;
  } catch (error) {
    clearTimeout(timeoutId);

    if (error instanceof ApiError) {
      throw error;
    }
    if (error instanceof SyntaxError) {
      throw new ApiError('Invalid response from server', 500);
    }
    // Handle timeout
    if (error instanceof Error && error.name === 'AbortError') {
      throw new ApiError('Request timeout. Please try again.', 408);
    }
    // Network error or other fetch failure
    throw new ApiError('Network error. Please check your connection.', 0);
  }
}

export interface User {
  id: string;
  email: string;
  name: string;
  is_admin?: boolean;
  created_at: string;
  updated_at: string;
}

export interface Account {
  id: string;
  user_id: string;
  currency: string;
  balance: number;
  created_at: string;
  updated_at: string;
}

export interface Transaction {
  id: string;
  type: string;
  status: string;
  amount: number;
  currency: string;
  exchange_rate?: number;
  description: string;
  counterparty?: string;
  direction: string;
  created_at: string;
}

export interface TransactionReceipt {
  id: string;
  type: string;
  status: string;
  amount: number;
  currency: string;
  exchange_rate?: number;
  converted_amount?: number;
  target_currency?: string;
  from_account_id?: string;
  to_account_id?: string;
  counterparty?: string;
  description: string;
  balance_before: number;
  balance_after: number;
  created_at: string;
  reference_number: string;
}

export interface AuthResponse {
  token: string;
  user: User;
}

export interface TransactionListResponse {
  transactions: Transaction[];
  total: number;
  page: number;
  limit: number;
}

export const api = {
  login: (email: string, password: string) =>
    apiRequest<AuthResponse>('/auth/login', {
      method: 'POST',
      body: { email, password },
    }),

  register: (email: string, password: string, name: string) =>
    apiRequest<AuthResponse>('/auth/register', {
      method: 'POST',
      body: { email, password, name },
    }),

  getMe: (token: string) =>
    apiRequest<User>('/auth/me', { token }),

  getAccounts: (token: string) =>
    apiRequest<{ accounts: Account[] }>('/accounts', { token }),

  getUsers: (token: string) =>
    apiRequest<{ users: Array<{ id: string; email: string; name: string }> }>('/users', { token }),

  transfer: (token: string, toUserEmail: string, currency: string, amount: number) =>
    apiRequest<Transaction>('/transactions/transfer', {
      method: 'POST',
      token,
      body: {
        to_user_email: toUserEmail,
        currency,
        amount,
        idempotency_key: generateIdempotencyKey()
      },
    }),

  exchange: (token: string, fromCurrency: string, toCurrency: string, amount: number) =>
    apiRequest<Transaction>('/transactions/exchange', {
      method: 'POST',
      token,
      body: {
        from_currency: fromCurrency,
        to_currency: toCurrency,
        amount,
        idempotency_key: generateIdempotencyKey()
      },
    }),

  getTransactions: (token: string, type?: string, page = 1, limit = 10) => {
    const params = new URLSearchParams();
    if (type) params.append('type', type);
    params.append('page', String(page));
    params.append('limit', String(limit));
    return apiRequest<TransactionListResponse>(`/transactions?${params}`, { token });
  },

  getTransactionReceipt: (token: string, transactionId: string) =>
    apiRequest<TransactionReceipt>(`/transactions/${transactionId}`, { token }),

  getExchangeRate: (token: string) =>
    apiRequest<{ USD_to_EUR: number; EUR_to_USD: number }>('/exchange-rate', { token }),
};
