import http from "k6/http";
import { check, sleep } from "k6";

export const options = {
  vus: 5,
  duration: "20s",
  thresholds: { http_req_duration: ["p(95)<250"] },
};

const BASE = __ENV.BASE_URL || "http://127.0.0.1:8082";

export default function () {
  const res = http.get(`${BASE}/health`);
  check(res, { "health 200": (r) => r.status === 200 });
  sleep(0.5);
}
