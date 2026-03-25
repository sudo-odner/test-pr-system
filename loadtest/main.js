import http from "k6/http";
import { check, sleep } from "k6";

export const options = {
  scenarios: {
    constant_request_rate: {
      executor: "constant-arrival-rate",
      rate: 100,
      timeUnit: "1s",
      duration: "2m",
      preAllocatedVUs: 50,
      maxVUs: 200,
    },
  },
  thresholds: {
    http_req_failed: ["rate<0.05"],
    "http_req_duration{endpoint:slots_list}": ["p(95)<200"],
    http_req_duration: ["p(95)<500"],
  },
};

const BASE_URL = "http://localhost:8080";

let token = "";
function getAuth() {
  if (token) return { headers: { Authorization: `Bearer ${token}` } };
  const res = http.post(
    `${BASE_URL}/dummyLogin`,
    JSON.stringify({ role: "user" }),
    {
      headers: { "Content-Type": "application/json" },
    },
  );
  token = res.json().token;
  return { headers: { Authorization: `Bearer ${token}` } };
}

export default function () {
  const authHeaders = getAuth();

  const roomsRes = http.get(`${BASE_URL}/rooms/list`, authHeaders);
  const rooms = roomsRes.json().rooms;
  if (!rooms || rooms.length === 0) return;

  const randomRoom = rooms[Math.floor(Math.random() * rooms.length)];

  const tomorrow = new Date();
  tomorrow.setDate(tomorrow.getDate() + 1);
  const dateStr = tomorrow.toISOString().split("T")[0];

  const slotsRes = http.get(
    `${BASE_URL}/rooms/${randomRoom.id}/slots/list?date=${dateStr}`,
    Object.assign({}, authHeaders, { tags: { endpoint: "slots_list" } }),
  );

  check(slotsRes, {
    "slots status is 200": (r) => r.status === 200,
  });

  const slots = slotsRes.json().slots;
  if (slots && slots.length > 0) {
    const randomSlot = slots[Math.floor(Math.random() * slots.length)];

    const bookingRes = http.post(
      `${BASE_URL}/bookings/create`,
      JSON.stringify({ slotId: randomSlot.id }),
      {
        headers: {
          "Content-Type": "application/json",
          Authorization: authHeaders.headers.Authorization,
        },
      },
    );

    check(bookingRes, {
      "booking success or conflict": (r) =>
        r.status === 201 || r.status === 409,
    });
  }
}
