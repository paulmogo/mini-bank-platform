'use client';

import { useEffect, useRef, useCallback } from 'react';
import { formatCurrency, formatDate } from '@/lib/utils';

interface TransactionReceipt {
  id: string;
  type: string;
  status: string;
  amount: number;
  currency: string;
  exchange_rate?: number;
  converted_amount?: number;
  target_currency?: string;
  counterparty?: string;
  description: string;
  balance_before: number;
  balance_after: number;
  created_at: string;
  reference_number: string;
}

interface TransactionReceiptModalProps {
  receipt: TransactionReceipt | null;
  onClose: () => void;
}

export default function TransactionReceiptModal({ receipt, onClose }: TransactionReceiptModalProps) {
  const modalRef = useRef<HTMLDivElement>(null);

  const handleKeyDown = useCallback((e: KeyboardEvent) => {
    if (e.key === 'Escape') {
      onClose();
    }
  }, [onClose]);

  useEffect(() => {
    document.addEventListener('keydown', handleKeyDown);
    return () => document.removeEventListener('keydown', handleKeyDown);
  }, [handleKeyDown]);

  if (!receipt) return null;

  const isTransfer = receipt.type === 'transfer';
  const isExchange = receipt.type === 'exchange';

  return (
    <div
      className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50"
      onClick={(e) => e.target === e.currentTarget && onClose()}
    >
      <div
        ref={modalRef}
        className="bg-white dark:bg-gray-800 rounded-lg shadow-xl max-w-md w-full mx-4 overflow-hidden"
        role="dialog"
        aria-modal="true"
        aria-labelledby="receipt-title"
      >
        {/* Header */}
        <div className={`px-6 py-4 ${receipt.status === 'completed' ? 'bg-green-500' : 'bg-yellow-500'}`}>
          <div className="flex items-center justify-between">
            <h3 id="receipt-title" className="text-lg font-bold text-white flex items-center gap-2">
              {receipt.status === 'completed' && (
                <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
                </svg>
              )}
              Transaction {receipt.status === 'completed' ? 'Successful' : 'Pending'}
            </h3>
            <button
              onClick={onClose}
              className="text-white hover:text-gray-200 transition-colors"
              aria-label="Close"
            >
              <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>
          <p className="text-green-100 text-sm mt-1">
            Reference: {receipt.reference_number}
          </p>
        </div>

        {/* Content */}
        <div className="px-6 py-4 space-y-4">
          {/* Amount Section */}
          <div className="text-center py-4 border-b border-gray-200 dark:border-gray-700">
            <p className="text-sm text-gray-500 dark:text-gray-400 mb-1">
              {isTransfer ? 'Amount Transferred' : 'Amount Exchanged'}
            </p>
            <p className="text-3xl font-bold text-gray-900 dark:text-white">
              {formatCurrency(receipt.amount, receipt.currency)}
            </p>
            {isExchange && receipt.converted_amount && receipt.target_currency && (
              <p className="text-lg text-green-600 dark:text-green-400 mt-1">
                = {formatCurrency(receipt.converted_amount, receipt.target_currency)}
              </p>
            )}
          </div>

          {/* Details */}
          <div className="space-y-3">
            <div className="flex justify-between">
              <span className="text-gray-500 dark:text-gray-400">Type</span>
              <span className="text-gray-900 dark:text-white font-medium capitalize">
                {receipt.type}
              </span>
            </div>

            {isTransfer && receipt.counterparty && (
              <div className="flex justify-between">
                <span className="text-gray-500 dark:text-gray-400">To</span>
                <span className="text-gray-900 dark:text-white font-medium">
                  {receipt.counterparty}
                </span>
              </div>
            )}

            {isExchange && receipt.exchange_rate && (
              <div className="flex justify-between">
                <span className="text-gray-500 dark:text-gray-400">Exchange Rate</span>
                <span className="text-gray-900 dark:text-white font-medium">
                  1 {receipt.currency} = {receipt.exchange_rate.toFixed(4)} {receipt.target_currency}
                </span>
              </div>
            )}

            <div className="flex justify-between">
              <span className="text-gray-500 dark:text-gray-400">Date & Time</span>
              <span className="text-gray-900 dark:text-white font-medium">
                {formatDate(receipt.created_at, true)}
              </span>
            </div>

            <div className="flex justify-between">
              <span className="text-gray-500 dark:text-gray-400">Status</span>
              <span className={`font-medium capitalize ${
                receipt.status === 'completed'
                  ? 'text-green-600 dark:text-green-400'
                  : 'text-yellow-600 dark:text-yellow-400'
              }`}>
                {receipt.status}
              </span>
            </div>
          </div>

          {/* Balance Summary */}
          <div className="bg-gray-50 dark:bg-gray-700/50 rounded-lg p-4 mt-4">
            <p className="text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
              Balance Summary
            </p>
            <div className="space-y-1 text-sm">
              <div className="flex justify-between">
                <span className="text-gray-500 dark:text-gray-400">Before</span>
                <span className="text-gray-900 dark:text-white">
                  {formatCurrency(receipt.balance_before, receipt.currency)}
                </span>
              </div>
              <div className="flex justify-between font-medium">
                <span className="text-gray-500 dark:text-gray-400">After</span>
                <span className="text-gray-900 dark:text-white">
                  {formatCurrency(receipt.balance_after, receipt.currency)}
                </span>
              </div>
            </div>
          </div>
        </div>

        {/* Footer */}
        <div className="px-6 py-4 bg-gray-50 dark:bg-gray-700/30">
          <button
            onClick={onClose}
            className="w-full bg-blue-600 text-white py-2 px-4 rounded-md hover:bg-blue-700 transition-colors font-medium"
          >
            Done
          </button>
        </div>
      </div>
    </div>
  );
}
