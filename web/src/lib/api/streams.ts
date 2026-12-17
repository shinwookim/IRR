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

export async function createStream(input: StreamInputParams) {
  const { data, error } = await api.POST("/api/v1/streams", {
    body: input,
  });

  if (error) {
    throw new Error(`Failed to create stream: ${error}`)
  }

  return data
}
