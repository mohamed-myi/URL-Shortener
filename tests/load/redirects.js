import http from "k6/http";
import { check, sleep } from "k6";

export const options = {
  scenarios: {
    redirects: {
      executor: "constant-vus",
      vus: 5000,
      duration: "30s"
    }
  },
  thresholds: {
    http_req_duration: ["p(95)<50"]
  }
};

const shortCode = __ENV.SHORT_CODE || "abc12345";
const baseUrl = __ENV.SHORTENER_URL || "http://localhost:8080";

export default function () {
  const response = http.get(`${baseUrl}/${shortCode}`, {
    redirects: 0,
    tags: { endpoint: "redirect" }
  });

  check(response, {
    "redirect status is 302": (r) => r.status === 302
  });

  sleep(0.1);
}
