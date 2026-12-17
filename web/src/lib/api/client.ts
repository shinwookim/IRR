import createClient from "openapi-typesafe-fetch";
import type { paths } from "./schema";

export const api = createClient<paths>({
  baseUrl: "/"
});
