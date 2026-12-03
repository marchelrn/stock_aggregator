import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { toast } from "react-toastify";
import { api, ApiError, getBaseUrl, getisProduction } from "../lib/api";
import { buildSummary, normalizeArray } from "../lib/portfolio";
import type {
  Broker,
  CashBreakdown,
  CashBreakdownResponse,
  CashMutationData,
  Holding,
  PortfolioSummary,
  StockPriceMap,
  StockPrice,
  Transaction,
  TransactionPayload,
  User,
  UserResponse,
  GmailSyncResponse,
  GmailSyncStatusResponse,
  CashMutationsResponse,
  SetupSyncResponse,
} from "../types";

interface PortfolioState {
  summary: PortfolioSummary | null;
  brokers: Broker[];
  holdings: Holding[];
  stockPrices: StockPriceMap;
  liveStockPrices: StockPriceMap;
  historyRevision: number;
  user: User | null;
}

interface PortfolioContextValue {
  state: PortfolioState;
  status: string;
  isError: boolean;
  setStatus: (message: string, error?: boolean) => void;
  loadDashboard: (options?: {
    silent?: boolean;
    refreshPrices?: boolean;
  }) => Promise<void>;
  setAllocationVisibility: (id: number, hidden: boolean) => Promise<void>;
  addBroker: (name: string, cash: number, pin?: string) => Promise<boolean>;
  addBrokerCash: (broker: Broker, cash: number) => Promise<boolean>;
  deleteBroker: (name: string) => Promise<boolean>;
  createTransaction: (payload: TransactionPayload) => Promise<boolean>;
  fetchStockPrices: (tickers: string) => Promise<boolean>;
  loadTransactionHistory: () => Promise<Transaction[]>;
  clearLiveStockPrices: () => void;
  addStock: (stock: {
    ticker: string;
    lot: number;
    avg_price: number;
    broker_id: number;
    broker_name?: string;
  }) => Promise<boolean>;
  syncStockSectors: () => Promise<boolean>;
  syncTradeConfirmations: (
    fullSync?: boolean,
  ) => Promise<GmailSyncResponse | null>;
  syncCashMutations: () => Promise<CashMutationsResponse | null>;
  syncSetupHistorical: (brokerName: string) => Promise<SetupSyncResponse>;
  loadCashMutations: () => Promise<CashMutationData[]>;
  getGmailSyncStatus: () => Promise<GmailSyncStatusResponse | null>;
  getCashBreakdown: (brokerId: number) => Promise<CashBreakdown | null>;
  setBrokerCashBase: (
    brokerId: number,
    cashBase: number,
  ) => Promise<CashBreakdown | null>;
}

const initialState: PortfolioState = {
  summary: null,
  brokers: [],
  holdings: [],
  stockPrices: {},
  liveStockPrices: {},
  historyRevision: 0,
  user: null,
};

const PortfolioContext = createContext<PortfolioContextValue | null>(null);

export function PortfolioProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<PortfolioState>(initialState);
  const [status, setStatusText] = useState("");
  const [isError, setIsError] = useState(false);

  const dashboardRequest = useRef(0);

  const setStatus = useCallback((message: string, error = false) => {
    setStatusText(message);
    setIsError(error);
    if (message !== "Loading data...") {
      if (error) toast.error(message);
      else toast.success(message);
    }
  }, []);

  const loadDashboard = useCallback(
    async (options: { silent?: boolean; refreshPrices?: boolean } = {}) => {
      const request = ++dashboardRequest.current;
      let { silent = false } = options;
      if (getisProduction()) {
        silent = true;
      }
      if (!silent) setStatus("Loading data...");

      try {
        const [userInfo, brokersResult, cachedResult] =
          await Promise.allSettled([
            api("/api/auth/user"),
            api("/brokers-details"),
            api<{ data: StockPrice[] }>("/prices/cache"),
          ]);

        if (request !== dashboardRequest.current) return;
        if (brokersResult.status === "rejected") throw brokersResult.reason;
        const user: User | null =
          userInfo.status === "fulfilled"
            ? ((userInfo.value as UserResponse)?.data ?? null)
            : null;

        if (user?.name) localStorage.setItem("userName", user.name);
        if (user?.email) localStorage.setItem("userEmail", user.email);
        const brokers = normalizeArray<Broker & { stocks_data: Holding[] }>(brokersResult.value);
        const holdings = brokers.flatMap(broker => broker.stocks_data);
        const uniqueTickers = [
          ...new Set(
            holdings
              .map((h) => String(h.ticker || "").toUpperCase())
              .filter(Boolean),
          ),
        ];

        let missingPrices: string[] = [];
        const stockPrices: StockPriceMap = {};
        const held = new Set(uniqueTickers);
        if (cachedResult.status === "fulfilled") {
          for (const row of cachedResult.value.data ?? []) {
            if (held.has(row.ticker)) stockPrices[row.ticker] = row;
          }
        }
        setState(prev => ({
          ...prev, user, brokers, holdings, stockPrices,
          summary: buildSummary(brokers, holdings, stockPrices),
          historyRevision: prev.historyRevision + 1,
        }));
        if (uniqueTickers.length > 0) {
          const tickerQuery = uniqueTickers.join(",");
          const query = new URLSearchParams({ ticker: tickerQuery });
          if (options.refreshPrices) query.set("refresh", "true");
          try {
            const response = await api<{
              data: StockPriceMap;
              not_found?: string[];
            }>(`/prices?${query}`, { cache: "no-store" });
            if (request !== dashboardRequest.current) return;
            const updated = { ...stockPrices, ...response.data };
            setState(prev => ({
              ...prev, stockPrices: updated,
              summary: buildSummary(prev.brokers, prev.holdings, updated),
            }));
            missingPrices = response.not_found || [];
          } catch (error) {
            if (options.refreshPrices) throw error;
          }
        }

        if (request !== dashboardRequest.current) return;
        if (missingPrices.length > 0) {
          if (!silent) setStatus(`Harga belum tersedia untuk ${missingPrices.join(", ")}`, true);
          return;
        }
        if (!silent) setStatus(`Data loaded from ${getBaseUrl()}`);
      } catch (error) {
        setStatus((error as Error).message, true);
      }
    },
    [setStatus],
  );

  const addBroker = useCallback(
    async (name: string, cash: number, pin?: string): Promise<boolean> => {
      try {
        const payload: Record<string, unknown> = { name, cash };
        if (pin) payload.pin = pin;

        await api("/broker", { method: "POST", body: JSON.stringify(payload) });
        setStatus(`Broker ${name} ditambahkan.`);
        await loadDashboard({ silent: true });
        return true;
      } catch (error) {
        setStatus((error as Error).message, true);
        return false;
      }
    },
    [setStatus, loadDashboard],
  );

  const addBrokerCash = useCallback(
    async (broker: Broker, cash: number): Promise<boolean> => {
      try {
        await api(`/broker/${broker.id}`, {
          method: "PUT",
          body: JSON.stringify({ cash }),
        });
        setStatus(
          `Cash sebesar Rp.${cash} berhasil ditambahkan ke broker ${broker.name} ${broker.id}.`,
        );
        await loadDashboard({ silent: true });
        return true;
      } catch (error) {
        setStatus((error as Error).message, true);
        return false;
      }
    },
    [setStatus, loadDashboard],
  );

  const deleteBroker = useCallback(
    async (name: string): Promise<boolean> => {
      try {
        await api(`/broker/${encodeURIComponent(name)}`, { method: "DELETE" });
        setStatus("Broker berhasil dihapus.");
        await loadDashboard({ silent: true });
        return true;
      } catch (error) {
        setStatus((error as Error).message, true);
        return false;
      }
    },
    [setStatus, loadDashboard],
  );

  const createTransaction = useCallback(
    async (payload: TransactionPayload): Promise<boolean> => {
      try {
        await api("/transaction", {
          method: "POST",
          body: JSON.stringify(payload),
        });
        setStatus(`Transaksi ${payload.type} ${payload.ticker} berhasil.`);
        await loadDashboard({ silent: true });
        return true;
      } catch (error) {
        setStatus((error as Error).message, true);
        return false;
      }
    },
    [setStatus, loadDashboard],
  );

  const loadTransactionHistory = useCallback(async (): Promise<
    Transaction[]
  > => {
    try {
      const res = await api<{ data?: Transaction[] }>("/transactions");
      if (!res.data || !Array.isArray(res.data)) {
        setStatus("Data transaksi tidak ditemukan.", true);
        return [];
      }
      return res.data;
    } catch (error) {
      setStatus((error as Error).message, true);
      return [];
    }
  }, [setStatus]);

  const fetchStockPrices = useCallback(
    async (tickers: string): Promise<boolean> => {
      try {
        const res = await api<{ data?: StockPriceMap; not_found?: string[] }>(
          `/prices?ticker=${encodeURIComponent(tickers)}`,
        );
        const data = res.data || {};
        const notFound = res.not_found || [];

        if (Object.keys(data).length === 0) {
          setStatus(`Data Ticker ${tickers} tidak ditemukan.`, true);
          return false;
        }

        // Sebagian ticker tidak dikembalikan oleh Yahoo → anggap permintaan gagal,
        // jangan tampilkan hasil sebagian seolah-olah semuanya valid.
        if (notFound.length > 0) {
          setState((prev) => ({ ...prev, liveStockPrices: {} }));
          setStatus(
            `Ticker tidak ditemukan: ${notFound.join(", ")}. Periksa kembali kode ticker.`,
            true,
          );
          return false;
        }

        setState((prev) => ({ ...prev, liveStockPrices: data }));
        setStatus(`Harga saham untuk ${tickers} berhasil diambil.`);
        return true;
      } catch (error) {
        const message = (error as Error)?.message || "";
        if (message.includes("No data found") || message.includes("400")) {
          setStatus(`Ticker ${tickers} tidak terdaftar di sistem.`, true);
        } else if (
          message.includes("429") ||
          message.includes("Too Many Requests")
        ) {
          setStatus(
            "Terlalu banyak permintaan, silakan coba lagi nanti.",
            true,
          );
        } else if (
          message.includes("Network Error") ||
          message.includes("Failed to fetch")
        ) {
          setStatus("Koneksi internet terputus.", true);
        } else {
          setStatus("Terjadi kesalahan teknis, silakan coba lagi.", true);
        }
        return false;
      }
    },
    [setStatus],
  );

  const clearLiveStockPrices = useCallback(() => {
    setState((prev) => ({ ...prev, liveStockPrices: {} }));
  }, []);

  const addStock = useCallback(
    async (stock: {
      ticker: string;
      lot: number;
      avg_price: number;
      broker_id: number;
      broker_name?: string;
    }): Promise<boolean> => {
      try {
        await api("/my/stock", {
          method: "POST",
          body: JSON.stringify({
            ticker: stock.ticker.toUpperCase().trim(),
            lot: Number(stock.lot),
            avg_price: Number(stock.avg_price),
            broker_id: Number(stock.broker_id),
            broker_name: stock.broker_name || "",
          }),
        });
        return true;
      } catch (error) {
        // Fallback to PUT if the stock holding already exists for this broker
        try {
          await api(
            `/my/stock/${encodeURIComponent(stock.ticker.toUpperCase().trim())}`,
            {
              method: "PUT",
              body: JSON.stringify({
                ticker: stock.ticker.toUpperCase().trim(),
                lot: Number(stock.lot),
                avg_price: Number(stock.avg_price),
                broker_id: Number(stock.broker_id),
                broker_name: stock.broker_name || "",
              }),
            },
          );
          return true;
        } catch (updateErr) {
          setStatus(
            (error as Error).message || (updateErr as Error).message,
            true,
          );
          return false;
        }
      }
    },
    [setStatus],
  );

  const syncStockSectors = useCallback(async (): Promise<boolean> => {
    try {
      setStatus("Menyinkronkan data sektor dari Yahoo Finance...");
      await api("/my/stocks/sync-sectors", { method: "POST" });
      setStatus("Data sektor berhasil disinkronkan dari Yahoo Finance.");
      await loadDashboard({ silent: true });
      return true;
    } catch (error) {
      setStatus((error as Error).message, true);
      return false;
    }
  }, [setStatus, loadDashboard]);

  const syncTradeConfirmations = useCallback(
    async (fullSync = false): Promise<GmailSyncResponse | null> => {
      try {
        setStatus(
          fullSync
            ? "Sinkronisasi penuh trade confirmation dari Gmail..."
            : "Menyinkronkan trade confirmation dari Gmail...",
        );
        const path = `/api/gmail/sync?full=${fullSync}&gemini=${allowGeminiForSync() ? 1 : 0}`;
        const res = await api<GmailSyncResponse>(path, { method: "POST" });
        const tradesSynced = res.TradesSynced ?? res.trades_synced ?? 0;
        const tradesFound = res.TradesFound ?? res.trades_found ?? 0;
        if (tradesSynced > 0 || tradesFound > 0) {
          await loadDashboard({ silent: true });
        }
        setStatus(res.Message ?? res.message ?? "Sync completed");
        return res;
      } catch (error) {
        setStatus((error as Error).message, true);
        return null;
      }
    },
    [setStatus, loadDashboard],
  );

  const syncCashMutations =
    useCallback(async (): Promise<CashMutationsResponse | null> => {
      try {
        setStatus("Menyinkronkan mutasi kas (deposit/penarikan) dari Gmail...");
        const res = await api<CashMutationsResponse>("/api/gmail/sync-cash", {
          method: "POST",
        });
        const mutationsSynced = res.MutationsSynced ?? 0;
        const mutationsFound = res.MutationsFound ?? 0;
        if (mutationsSynced > 0 || mutationsFound > 0) {
          await loadDashboard({ silent: true });
        }
        setStatus(res.Message ?? "Sync completed");
        return res;
      } catch (error) {
        setStatus((error as Error).message, true);
        return null;
      }
    }, [setStatus, loadDashboard]);

  const getGmailSyncStatus =
    useCallback(async (): Promise<GmailSyncStatusResponse | null> => {
      try {
        const res = await api<GmailSyncStatusResponse>("/api/gmail/status");
        return res;
      } catch (error) {
        setStatus((error as Error).message, true);
        return null;
      }
    }, [setStatus]);

  const syncSetupHistorical = useCallback(
    async (brokerName: string): Promise<SetupSyncResponse> => {
      const path = "/api/gmail/setup-sync";
      const start = await api<{ job_id: string } | SetupSyncResponse>(
        path + `?async=1&gemini=${allowGeminiForSync() ? 1 : 0}`,
        {
          body: JSON.stringify({ broker_name: brokerName }),
          method: "POST",
        },
      );
      if (!("job_id" in start)) return start;

      type Progress =
        | { running: true }
        | { running: false; result: SetupSyncResponse };
      let failures = 0;
      for (;;) {
        await new Promise((resolve) => window.setTimeout(resolve, 3000));
        let status: Progress;
        try {
          status = await api<Progress>(
            path + "/" + encodeURIComponent(start.job_id),
            { cache: "no-store" },
          );
          failures = 0;
        } catch (err) {
          if (++failures >= 4 || (err instanceof ApiError && err.status < 500))
            throw err;
          continue;
        }
        if (!status.running) {
          if (status.result.trade_warning)
            toast.warn(status.result.trade_warning, { autoClose: false });
          else if (status.result.trade_sync?.message)
            toast.info(status.result.trade_sync.message);
          return status.result;
        }
      }
    },
    [],
  );

  const loadCashMutations = useCallback(async (): Promise<
    CashMutationData[]
  > => {
    try {
      const res = await api<{ data?: CashMutationData[] }>(
        "/api/gmail/cash-mutations",
      );
      return res.data ?? [];
    } catch (error) {
      setStatus((error as Error).message, true);
      return [];
    }
  }, [setStatus]);

  const getCashBreakdown = useCallback(
    async (brokerId: number): Promise<CashBreakdown | null> => {
      try {
        const res = await api<CashBreakdownResponse>(
          `/cash-breakdown/${brokerId}`,
        );
        return res.data ?? null;
      } catch (error) {
        setStatus((error as Error).message, true);
        return null;
      }
    },
    [setStatus],
  );

  const setBrokerCashBase = useCallback(
    async (
      brokerId: number,
      cashBase: number,
    ): Promise<CashBreakdown | null> => {
      try {
        const res = await api<CashBreakdownResponse>(
          `/broker/${brokerId}/cash-base`,
          {
            method: "PUT",
            body: JSON.stringify({ cash_base: cashBase }),
          },
        );
        setStatus("Saldo kas disimpan.");
        await loadDashboard({ silent: true });
        return res.data ?? null;
      } catch (error) {
        setStatus((error as Error).message, true);
        return null;
      }
    },
    [setStatus, loadDashboard],
  );

  const setAllocationVisibility = useCallback(async (id: number, hidden: boolean) => {
    await api(`/broker/${id}/allocation-visibility`, {
      method: "PATCH",
      body: JSON.stringify({ hidden_from_allocation_card: hidden }),
    });
    setState(prev => ({
      ...prev,
      brokers: prev.brokers.map(broker => Number(broker.id) === id
        ? { ...broker, hidden_from_allocation_card: hidden } : broker),
    }));
  }, []);

  const value = useMemo<PortfolioContextValue>(
    () => ({
      state,
      status,
      isError,
      setStatus,
      loadDashboard,
      setAllocationVisibility,
      addBroker,
      addBrokerCash,
      deleteBroker,
      createTransaction,
      fetchStockPrices,
      loadTransactionHistory,
      clearLiveStockPrices,
      addStock,
      syncStockSectors,
      syncTradeConfirmations,
      syncCashMutations,
      syncSetupHistorical,
      loadCashMutations,
      getGmailSyncStatus,
      getCashBreakdown,
      setBrokerCashBase,
    }),
    [
      state,
      status,
      isError,
      setStatus,
      loadDashboard,
      setAllocationVisibility,
      addBroker,
      addBrokerCash,
      deleteBroker,
      createTransaction,
      fetchStockPrices,
      loadTransactionHistory,
      clearLiveStockPrices,
      addStock,
      syncStockSectors,
      syncTradeConfirmations,
      syncCashMutations,
      syncSetupHistorical,
      loadCashMutations,
      getGmailSyncStatus,
      getCashBreakdown,
      setBrokerCashBase,
    ],
  );

  return (
    <PortfolioContext.Provider value={value}>
      {children}
    </PortfolioContext.Provider>
  );
}

export function usePortfolio(): PortfolioContextValue {
  const ctx = useContext(PortfolioContext);
  if (!ctx) {
    throw new Error("usePortfolio must be used within a PortfolioProvider");
  }
  return ctx;
}

function allowGeminiForSync(): boolean {
  const provider = import.meta.env.VITE_TC_FALLBACK_PROVIDER;
  if (provider === "ollama" || provider === "docling") return false;
  return window.confirm(
    "Izinkan Google Gemini membaca PDF konfirmasi transaksi yang gagal dibaca selama sinkronisasi ini? PDF lengkap dapat memuat nama dan nomor rekening. Transaksi yang lolos validasi akan disimpan otomatis. Pilih Batal untuk melanjutkan dengan parser lokal saja.",
  );
}
