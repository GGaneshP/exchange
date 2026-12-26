import type { Instrument } from "@qbit/shared-types";
export class QbitApi {
  constructor(private readonly baseUrl: string) {}
  private async get<T>(path: string, signal?: AbortSignal): Promise<T> {
    const response=await fetch(new URL(path,this.baseUrl),{method:"GET",cache:"no-store",signal});
    if(!response.ok) throw new Error("Qbit API unavailable");
    return response.json() as Promise<T>;
  }
  health(signal?:AbortSignal) { return this.get<{status:string;service:string}>("/health",signal); }
  instruments(signal?:AbortSignal) { return this.get<{data_mode:"synthetic";instruments:Instrument[]}>("/api/v1/instruments",signal); }
}
