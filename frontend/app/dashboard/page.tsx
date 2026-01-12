'use client';

import { useEffect, useState, useCallback, useMemo } from 'react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { useAuth } from '@/lib/auth';
import { api, Account, Transaction, TransactionReceipt, ApiError } from '@/lib/api';
import Navigation from '@/components/Navigation';
import TransactionReceiptModal from '@/components/TransactionReceiptModal';
import { formatCurrency, formatDate, validateAmount, EXCHANGE_RATE_USD_TO_EUR, calculateExchange } from '@/lib/utils';

export default function DashboardPage() {
  const { token, isLoading: authLoading, isAuthenticated } = useAuth();
  const router = useRouter();
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [recentTransactions, setRecentTransactions] = useState<Transaction[]>([]);
  const [users, setUsers] = useState<Array<{ id: string; email: string; name: string }>>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  // Transfer form state
  const [transferEmail, setTransferEmail] = useState('');
  const [transferCurrency, setTransferCurrency] = useState('USD');
  const [transferAmount, setTransferAmount] = useState('');
  const [transferLoading, setTransferLoading] = useState(false);
  const [showTransferConfirm, setShowTransferConfirm] = useState(false);

  // Exchange form state
  const [exchangeFrom, setExchangeFrom] = useState('USD');
  const [exchangeAmount, setExchangeAmount] = useState('');
  const [exchangeLoading, setExchangeLoading] = useState(false);
  const [showExchangeConfirm, setShowExchangeConfirm] = useState(false);

  // Receipt modal state
  const [receiptData, setReceiptData] = useState<TransactionReceipt | null>(null);
  const [showReceipt, setShowReceipt] = useState(false);

  // Memoized balance lookups
  const usdBalance = useMemo(() => {
    const account = accounts.find(a => a.currency === 'USD');
    return account?.balance ?? 0;
  }, [accounts]);

  const eurBalance = useMemo(() => {
    const account = accounts.find(a => a.currency === 'EUR');
    return account?.balance ?? 0;
  }, [accounts]);

  const getBalanceForCurrency = useCallback((currency: string) => {
    return currency === 'USD' ? usdBalance : eurBalance;
  }, [usdBalance, eurBalance]);

  // Auto-dismiss success messages
  useEffect(() => {
    if (success) {
      const timer = setTimeout(() => setSuccess(''), 5000);
      return () => clearTimeout(timer);
    }
  }, [success]);

  const loadData = useCallback(async () => {
    if (!token) return;

    setIsLoading(true);
    try {
      const [accountsData, transactionsData, usersData] = await Promise.all([
        api.getAccounts(token),
        api.getTransactions(token, undefined, 1, 5),
        api.getUsers(token),
      ]);
      setAccounts(accountsData.accounts || []);
      setRecentTransactions(transactionsData.transactions || []);
      setUsers(usersData.users || []);
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
      } else {
        setError('Failed to load data');
      }
    } finally {
      setIsLoading(false);
    }
  }, [token]);

  useEffect(() => {
    if (!authLoading && !isAuthenticated) {
      router.push('/login');
    }
  }, [isAuthenticated, authLoading, router]);

  useEffect(() => {
    if (token) {
      loadData();
    }
  }, [token, loadData]);

  const fetchReceipt = async (transactionId: string) => {
    if (!token) return;
    try {
      const receipt = await api.getTransactionReceipt(token, transactionId);
      setReceiptData(receipt);
      setShowReceipt(true);
    } catch (err) {
      console.error('Failed to fetch receipt:', err);
    }
  };

  const handleTransferClick = () => {
    setError('');

    const amount = parseFloat(transferAmount);
    const validation = validateAmount(amount);
    if (!validation.valid) {
      setError(validation.message || 'Invalid amount');
      return;
    }

    const balance = getBalanceForCurrency(transferCurrency);
    if (amount > balance) {
      setError(`Insufficient funds. Your ${transferCurrency} balance is ${formatCurrency(balance, transferCurrency)}`);
      return;
    }

    if (!transferEmail) {
      setError('Please select a recipient');
      return;
    }

    setShowTransferConfirm(true);
  };

  const handleTransfer = async () => {
    if (!token) return;
    setTransferLoading(true);
    setError('');
    setSuccess('');

    try {
      const result = await api.transfer(token, transferEmail, transferCurrency, parseFloat(transferAmount));
      setSuccess('Transfer completed successfully!');
      setTransferEmail('');
      setTransferAmount('');
      setShowTransferConfirm(false);
      loadData();

      // Fetch and show receipt
      if (result?.id) {
        fetchReceipt(result.id);
      }
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
      } else {
        setError('Transfer failed');
      }
    } finally {
      setTransferLoading(false);
    }
  };

  const handleExchangeClick = () => {
    setError('');

    const amount = parseFloat(exchangeAmount);
    const validation = validateAmount(amount);
    if (!validation.valid) {
      setError(validation.message || 'Invalid amount');
      return;
    }

    const balance = getBalanceForCurrency(exchangeFrom);
    if (amount > balance) {
      setError(`Insufficient funds. Your ${exchangeFrom} balance is ${formatCurrency(balance, exchangeFrom)}`);
      return;
    }

    setShowExchangeConfirm(true);
  };

  const handleExchange = async () => {
    if (!token) return;
    setExchangeLoading(true);
    setError('');
    setSuccess('');

    const toCurrency = exchangeFrom === 'USD' ? 'EUR' : 'USD';
    try {
      const result = await api.exchange(token, exchangeFrom, toCurrency, parseFloat(exchangeAmount));
      setSuccess('Exchange completed successfully!');
      setExchangeAmount('');
      setShowExchangeConfirm(false);
      loadData();

      // Fetch and show receipt
      if (result?.id) {
        fetchReceipt(result.id);
      }
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
      } else {
        setError('Exchange failed');
      }
    } finally {
      setExchangeLoading(false);
    }
  };

  const getExchangedAmount = useCallback(() => {
    const amount = parseFloat(exchangeAmount) || 0;
    return calculateExchange(amount, exchangeFrom).toFixed(2);
  }, [exchangeAmount, exchangeFrom]);

  // Transfer button disabled state
  const isTransferDisabled = useMemo(() => {
    if (!transferEmail || !transferAmount) return true;
    const amount = parseFloat(transferAmount);
    return isNaN(amount) || amount <= 0;
  }, [transferEmail, transferAmount]);

  // Exchange button disabled state
  const isExchangeDisabled = useMemo(() => {
    if (!exchangeAmount) return true;
    const amount = parseFloat(exchangeAmount);
    return isNaN(amount) || amount <= 0;
  }, [exchangeAmount]);

  if (authLoading || isLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-gray-50 dark:bg-gray-900">
        <div className="flex flex-col items-center gap-2">
          <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
          <span className="text-gray-600 dark:text-gray-400">Loading...</span>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-50 dark:bg-gray-900">
      <Navigation currentPage="dashboard" />

      <main className="max-w-7xl mx-auto py-6 px-4 sm:px-6 lg:px-8">
        {error && (
          <div className="mb-4 bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded flex items-center justify-between">
            <span>{error}</span>
            <button onClick={() => setError('')} className="text-red-700 hover:text-red-900">
              <svg className="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
                <path fillRule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clipRule="evenodd" />
              </svg>
            </button>
          </div>
        )}
        {success && (
          <div className="mb-4 bg-green-100 border border-green-400 text-green-700 px-4 py-3 rounded flex items-center justify-between">
            <span>{success}</span>
            <button onClick={() => setSuccess('')} className="text-green-700 hover:text-green-900">
              <svg className="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
                <path fillRule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clipRule="evenodd" />
              </svg>
            </button>
          </div>
        )}

        {/* Account Balances */}
        <div className="mb-8">
          <h2 className="text-2xl font-bold text-gray-900 dark:text-white mb-4">Your Accounts</h2>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            {accounts.map((account) => (
              <div
                key={account.id}
                className="bg-white dark:bg-gray-800 rounded-lg shadow p-6"
              >
                <div className="flex justify-between items-center">
                  <div className="flex items-center gap-2">
                    <span className="text-2xl">{account.currency === 'USD' ? '$' : '\u20AC'}</span>
                    <span className="text-lg font-medium text-gray-500 dark:text-gray-400">
                      {account.currency} Account
                    </span>
                  </div>
                  <span className="text-2xl font-bold text-gray-900 dark:text-white">
                    {formatCurrency(account.balance, account.currency)}
                  </span>
                </div>
              </div>
            ))}
          </div>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
          {/* Transfer Form */}
          <div className="bg-white dark:bg-gray-800 rounded-lg shadow p-6">
            <h3 className="text-lg font-bold text-gray-900 dark:text-white mb-4 flex items-center gap-2">
              <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M8 7h12m0 0l-4-4m4 4l-4 4m0 6H4m0 0l4 4m-4-4l4-4" />
              </svg>
              Transfer Money
            </h3>
            <div className="space-y-4">
              <div>
                <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                  Recipient
                </label>
                <select
                  value={transferEmail}
                  onChange={(e) => setTransferEmail(e.target.value)}
                  className="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md dark:bg-gray-700 dark:text-white focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                >
                  <option value="">Select recipient</option>
                  {users.map((u) => (
                    <option key={u.id} value={u.email}>
                      {u.name} ({u.email})
                    </option>
                  ))}
                </select>
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                  Currency
                </label>
                <select
                  value={transferCurrency}
                  onChange={(e) => setTransferCurrency(e.target.value)}
                  className="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md dark:bg-gray-700 dark:text-white focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                >
                  <option value="USD">USD (Balance: {formatCurrency(usdBalance, 'USD')})</option>
                  <option value="EUR">EUR (Balance: {formatCurrency(eurBalance, 'EUR')})</option>
                </select>
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                  Amount
                </label>
                <input
                  type="number"
                  step="0.01"
                  min="0.01"
                  max="1000000"
                  value={transferAmount}
                  onChange={(e) => setTransferAmount(e.target.value)}
                  className="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md dark:bg-gray-700 dark:text-white focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                  placeholder="0.00"
                />
              </div>
              <button
                onClick={handleTransferClick}
                disabled={isTransferDisabled}
                className="w-full bg-blue-600 text-white py-2 px-4 rounded-md hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
              >
                Transfer
              </button>
            </div>
          </div>

          {/* Exchange Form */}
          <div className="bg-white dark:bg-gray-800 rounded-lg shadow p-6">
            <h3 className="text-lg font-bold text-gray-900 dark:text-white mb-4 flex items-center gap-2">
              <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 8c-1.657 0-3 .895-3 2s1.343 2 3 2 3 .895 3 2-1.343 2-3 2m0-8c1.11 0 2.08.402 2.599 1M12 8V7m0 1v8m0 0v1m0-1c-1.11 0-2.08-.402-2.599-1M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              Exchange Currency
            </h3>
            <div className="space-y-4">
              <div>
                <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                  From Currency
                </label>
                <select
                  value={exchangeFrom}
                  onChange={(e) => setExchangeFrom(e.target.value)}
                  className="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md dark:bg-gray-700 dark:text-white focus:ring-2 focus:ring-green-500 focus:border-transparent"
                >
                  <option value="USD">USD (Balance: {formatCurrency(usdBalance, 'USD')})</option>
                  <option value="EUR">EUR (Balance: {formatCurrency(eurBalance, 'EUR')})</option>
                </select>
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">
                  Amount
                </label>
                <input
                  type="number"
                  step="0.01"
                  min="0.01"
                  max="1000000"
                  value={exchangeAmount}
                  onChange={(e) => setExchangeAmount(e.target.value)}
                  className="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md dark:bg-gray-700 dark:text-white focus:ring-2 focus:ring-green-500 focus:border-transparent"
                  placeholder="0.00"
                />
              </div>
              <div className="bg-gray-50 dark:bg-gray-700 p-4 rounded-md">
                <p className="text-sm text-gray-600 dark:text-gray-300">
                  Exchange Rate: 1 USD = {EXCHANGE_RATE_USD_TO_EUR} EUR
                </p>
                {exchangeAmount && parseFloat(exchangeAmount) > 0 && (
                  <p className="text-lg font-semibold text-gray-900 dark:text-white mt-2">
                    You will receive: {getExchangedAmount()} {exchangeFrom === 'USD' ? 'EUR' : 'USD'}
                  </p>
                )}
              </div>
              <button
                onClick={handleExchangeClick}
                disabled={isExchangeDisabled}
                className="w-full bg-green-600 text-white py-2 px-4 rounded-md hover:bg-green-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
              >
                Exchange
              </button>
            </div>
          </div>
        </div>

        {/* Recent Transactions */}
        <div className="mt-8">
          <div className="flex justify-between items-center mb-4">
            <h2 className="text-2xl font-bold text-gray-900 dark:text-white">Recent Transactions</h2>
            <Link
              href="/transactions"
              className="text-blue-600 hover:text-blue-800 dark:text-blue-400 flex items-center gap-1"
            >
              View All
              <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 5l7 7-7 7" />
              </svg>
            </Link>
          </div>
          <div className="bg-white dark:bg-gray-800 rounded-lg shadow overflow-hidden">
            {recentTransactions.length === 0 ? (
              <div className="p-6 text-center text-gray-500 dark:text-gray-400">
                No transactions yet
              </div>
            ) : (
              <table className="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
                <thead className="bg-gray-50 dark:bg-gray-700">
                  <tr>
                    <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-300 uppercase tracking-wider">
                      Type
                    </th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-300 uppercase tracking-wider">
                      Amount
                    </th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-300 uppercase tracking-wider">
                      Details
                    </th>
                    <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-300 uppercase tracking-wider">
                      Date
                    </th>
                  </tr>
                </thead>
                <tbody className="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
                  {recentTransactions.map((tx) => (
                    <tr
                      key={tx.id}
                      className="hover:bg-gray-50 dark:hover:bg-gray-700 cursor-pointer"
                      onClick={() => fetchReceipt(tx.id)}
                    >
                      <td className="px-6 py-4 whitespace-nowrap">
                        <span
                          className={`px-2 py-1 text-xs font-semibold rounded-full ${
                            tx.type === 'transfer'
                              ? 'bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200'
                              : 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200'
                          }`}
                        >
                          {tx.type}
                        </span>
                      </td>
                      <td className="px-6 py-4 whitespace-nowrap">
                        <span
                          className={`font-semibold ${
                            tx.direction === 'out'
                              ? 'text-red-600 dark:text-red-400'
                              : tx.direction === 'in'
                              ? 'text-green-600 dark:text-green-400'
                              : 'text-gray-900 dark:text-white'
                          }`}
                        >
                          {tx.direction === 'out' ? '-' : tx.direction === 'in' ? '+' : ''}
                          {formatCurrency(tx.amount, tx.currency)}
                        </span>
                      </td>
                      <td className="px-6 py-4 whitespace-nowrap text-gray-500 dark:text-gray-400">
                        {tx.counterparty || tx.description}
                      </td>
                      <td className="px-6 py-4 whitespace-nowrap text-gray-500 dark:text-gray-400">
                        {formatDate(tx.created_at)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>
        </div>
      </main>

      {/* Transfer Confirmation Modal */}
      {showTransferConfirm && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
          <div className="bg-white dark:bg-gray-800 rounded-lg p-6 max-w-md w-full mx-4">
            <h3 className="text-lg font-bold text-gray-900 dark:text-white mb-4">Confirm Transfer</h3>
            <p className="text-gray-600 dark:text-gray-300 mb-4">
              Are you sure you want to transfer{' '}
              <span className="font-semibold">{formatCurrency(parseFloat(transferAmount), transferCurrency)}</span>{' '}
              to <span className="font-semibold">{transferEmail}</span>?
            </p>
            <div className="flex gap-4">
              <button
                onClick={() => setShowTransferConfirm(false)}
                className="flex-1 bg-gray-300 dark:bg-gray-600 text-gray-700 dark:text-gray-200 py-2 px-4 rounded-md hover:bg-gray-400 dark:hover:bg-gray-500 transition-colors"
              >
                Cancel
              </button>
              <button
                onClick={handleTransfer}
                disabled={transferLoading}
                className="flex-1 bg-blue-600 text-white py-2 px-4 rounded-md hover:bg-blue-700 disabled:opacity-50 transition-colors"
              >
                {transferLoading ? 'Processing...' : 'Confirm'}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Exchange Confirmation Modal */}
      {showExchangeConfirm && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
          <div className="bg-white dark:bg-gray-800 rounded-lg p-6 max-w-md w-full mx-4">
            <h3 className="text-lg font-bold text-gray-900 dark:text-white mb-4">Confirm Exchange</h3>
            <p className="text-gray-600 dark:text-gray-300 mb-4">
              Are you sure you want to exchange{' '}
              <span className="font-semibold">{formatCurrency(parseFloat(exchangeAmount), exchangeFrom)}</span>{' '}
              for{' '}
              <span className="font-semibold">
                {formatCurrency(parseFloat(getExchangedAmount()), exchangeFrom === 'USD' ? 'EUR' : 'USD')}
              </span>?
            </p>
            <div className="flex gap-4">
              <button
                onClick={() => setShowExchangeConfirm(false)}
                className="flex-1 bg-gray-300 dark:bg-gray-600 text-gray-700 dark:text-gray-200 py-2 px-4 rounded-md hover:bg-gray-400 dark:hover:bg-gray-500 transition-colors"
              >
                Cancel
              </button>
              <button
                onClick={handleExchange}
                disabled={exchangeLoading}
                className="flex-1 bg-green-600 text-white py-2 px-4 rounded-md hover:bg-green-700 disabled:opacity-50 transition-colors"
              >
                {exchangeLoading ? 'Processing...' : 'Confirm'}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Transaction Receipt Modal */}
      {showReceipt && receiptData && (
        <TransactionReceiptModal
          receipt={receiptData}
          onClose={() => {
            setShowReceipt(false);
            setReceiptData(null);
          }}
        />
      )}
    </div>
  );
}
