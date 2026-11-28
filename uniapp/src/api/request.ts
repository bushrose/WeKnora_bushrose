import { getServiceConfig } from "../utils/storage";

type RequestOptions = {
  method?: "OPTIONS" | "GET" | "HEAD" | "POST" | "PUT" | "DELETE" | "TRACE" | "CONNECT";
  data?: unknown;
  header?: Record<string, string>;
};

function extractErrorMessage(data: unknown, statusCode: number): string {
  if (data && typeof data === "object") {
    const payload = data as Record<string, unknown>;
    const error = payload.error as Record<string, unknown> | undefined;

    if (typeof error?.message === "string") {
      return error.message;
    }
    if (typeof payload.message === "string") {
      return payload.message;
    }
  }

  return `HTTP ${statusCode}`;
}

export function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const settings = getServiceConfig();

  if (!settings.baseUrl) {
    return Promise.reject(new Error("请先配置 WeKnora 服务地址"));
  }
  if (!settings.apiKey) {
    return Promise.reject(new Error("请先配置 WeKnora API Key"));
  }

  let baseUrl = settings.baseUrl;
  if (baseUrl.endsWith("/api/v1")) {
    baseUrl = baseUrl.slice(0, -7);
  }
  if (baseUrl.endsWith("/")) {
    baseUrl = baseUrl.slice(0, -1);
  }

  return new Promise<T>((resolve, reject) => {
    uni.request({
      url: `${baseUrl}${path}`,
      method: options.method || "GET",
      data: (options.data || undefined) as string | ArrayBuffer | Record<string, unknown> | undefined,
      header: {
        "Content-Type": "application/json",
        "X-API-Key": settings.apiKey,
        "X-Request-ID": `uni-${Date.now()}-${Math.random().toString(16).slice(2)}`,
        ...(options.header || {})
      },
      success(response) {
        if (response.statusCode >= 200 && response.statusCode < 300) {
          resolve(response.data as T);
          return;
        }

        reject(new Error(extractErrorMessage(response.data, response.statusCode)));
      },
      fail(error) {
        reject(new Error(error.errMsg || "网络请求失败"));
      }
    });
  });
}
