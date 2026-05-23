const host = typeof window !== 'undefined' ? window.location.hostname : 'localhost';
const port = typeof window !== 'undefined' ? window.location.port : '80';

export default class AppConfigs {
  private static readonly SERVER_PORT: string = port.startsWith("80") ? "9091" : port;
  private static readonly SERVER_HOST: string = host ? host : 'localhost';
  private static readonly SERVER_PROTOCOL: string = "https";

  /**
   * getServerURL returns the API base URL.
   * Uses VITE_API_URL env var if set, otherwise derives from window.location.
   */
  public static getServerURL(): string {
    const API_URL = import.meta.env.VITE_API_URL;
    if (import.meta.env.DEV) {
      console.log("API_URL=" + API_URL);
    }
    const SERVER_URL: string = (API_URL ? API_URL : (this.SERVER_PROTOCOL + "://" + this.SERVER_HOST + ":" + this.SERVER_PORT)) + "/api";
    if (import.meta.env.DEV) {
      console.log("SERVER_URL=" + SERVER_URL);
    }
    return SERVER_URL;
  }
}
