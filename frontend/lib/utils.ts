// Currency formatting utility
export function formatCurrency(amount: number, currency: string): string {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency,
  }).format(amount);
}

// Date formatting utility
export function formatDate(dateString: string, includeYear = false): string {
  const options: Intl.DateTimeFormatOptions = {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  };
  if (includeYear) {
    options.year = 'numeric';
  }
  return new Date(dateString).toLocaleDateString('en-US', options);
}

// Input validation utilities
export function validateEmail(email: string): { valid: boolean; message: string } {
  // RFC 5322 compliant email validation (more comprehensive)
  const emailRegex = /^[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$/;
  const isValid = emailRegex.test(email) && email.length <= 254;
  return {
    valid: isValid,
    message: isValid ? '' : 'Please enter a valid email address'
  };
}

export function validatePassword(password: string): { valid: boolean; message: string } {
  if (password.length < 12) {
    return { valid: false, message: 'Password must be at least 12 characters' };
  }
  if (password.length > 128) {
    return { valid: false, message: 'Password must not exceed 128 characters' };
  }

  const hasUpper = /[A-Z]/.test(password);
  const hasLower = /[a-z]/.test(password);
  const hasNumber = /[0-9]/.test(password);
  const hasSpecial = /[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]/.test(password);

  if (!hasUpper) {
    return { valid: false, message: 'Password must contain at least one uppercase letter' };
  }
  if (!hasLower) {
    return { valid: false, message: 'Password must contain at least one lowercase letter' };
  }
  if (!hasNumber) {
    return { valid: false, message: 'Password must contain at least one number' };
  }
  if (!hasSpecial) {
    return { valid: false, message: 'Password must contain at least one special character' };
  }

  return { valid: true, message: '' };
}

export function validateAmount(amount: string | number, maxAmount?: number): { valid: boolean; message: string } {
  const num = typeof amount === 'string' ? parseFloat(amount) : amount;
  if (isNaN(num) || num <= 0) {
    return { valid: false, message: 'Please enter a valid amount greater than 0' };
  }
  if (num > 1000000) {
    return { valid: false, message: 'Maximum amount is 1,000,000' };
  }
  if (maxAmount !== undefined && num > maxAmount) {
    return { valid: false, message: `Insufficient funds. Maximum: ${formatCurrency(maxAmount, 'USD')}` };
  }
  return { valid: true, message: '' };
}

export function validateName(name: string): { valid: boolean; message: string } {
  const trimmed = name.trim();
  if (trimmed.length < 2) {
    return { valid: false, message: 'Name must be at least 2 characters' };
  }
  if (trimmed.length > 100) {
    return { valid: false, message: 'Name must be less than 100 characters' };
  }
  return { valid: true, message: '' };
}

// Exchange rate constant
export const EXCHANGE_RATE_USD_TO_EUR = 0.92;

// Calculate exchange
export function calculateExchange(amount: number, fromCurrency: string): number {
  if (fromCurrency === 'USD') {
    return Math.round(amount * EXCHANGE_RATE_USD_TO_EUR * 100) / 100;
  }
  return Math.round(amount / EXCHANGE_RATE_USD_TO_EUR * 100) / 100;
}
