import { api } from "./client";
import type { components } from "./schema";

export type Stream = components["schemas"]['Stream'];
export type StreamInputParams = components["schemas"]["StreamInputParams"];

export async function listStreams(): Promise<Stream[]> {
  const { data, error, response } = await api.GET("/api/v1/streams");

  if (!response.ok) {
    throw new Error(`Failed to fetch streams: ${response.status} ${error}`);
  }

  return data?.streams ?? [];
}
