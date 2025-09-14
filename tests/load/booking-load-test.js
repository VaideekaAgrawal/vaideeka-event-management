import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate } from 'k6/metrics';
export const bookingSuccessRate = new Rate('booking_success_rate');
export const bookingErrorRate = new Rate('booking_error_rate');
export const options = {
  stages: [
    { duration: '2m', target: 100 },
    { duration: '5m', target: 100 },
    { duration: '2m', target: 200 },
    { duration: '5m', target: 200 }, 
    { duration: '2m', target: 0 },   
  ],
  thresholds: {
    booking_success_rate: ['rate>0.95'], 
    http_req_duration: ['p(95)<2000'],   
    http_req_failed: ['rate<0.05'],      
  },
};
const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const EVENTS = [
  '660e8400-e29b-41d4-a716-446655440000', 
  '660e8400-e29b-41d4-a716-446655440001', 
  '660e8400-e29b-41d4-a716-446655440002', 
];
const JWT_TOKEN = __ENV.JWT_TOKEN || 'your-jwt-token-here';
const headers = {
  'Content-Type': 'application/json',
  'Authorization': `Bearer ${JWT_TOKEN}`,
};
function generateIdempotencyKey() {
  return `load-test-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`;
}
export function testBooking() {
  const eventId = EVENTS[Math.floor(Math.random() * EVENTS.length)];
  const quantity = Math.floor(Math.random() * 3) + 1; 
  const idempotencyKey = generateIdempotencyKey();
  const payload = {
    qty: quantity,
    idempotency_key: idempotencyKey,
    comment: `Load test booking - ${new Date().toISOString()}`,
  };
  const response = http.post(
    `${BASE_URL}/api/v1/events/${eventId}/book`,
    JSON.stringify(payload),
    { headers }
  );
  const success = check(response, {
    'booking request successful': (r) => r.status === 201 || r.status === 409,
    'response time < 2s': (r) => r.timings.duration < 2000,
    'response has booking ID or error': (r) => {
      try {
        const body = JSON.parse(r.body);
        return body.data?.id || body.error;
      } catch {
        return false;
      }
    },
  });
  bookingSuccessRate.add(success);
  bookingErrorRate.add(!success);
  if (response.status === 409) {
    console.log(`Event sold out: ${eventId}`);
  }
  return response;
}
export function testEventCapacity() {
  const eventId = EVENTS[Math.floor(Math.random() * EVENTS.length)];
  const response = http.get(
    `${BASE_URL}/api/v1/events/${eventId}/capacity`,
    { headers: { 'Authorization': `Bearer ${JWT_TOKEN}` } }
  );
  check(response, {
    'capacity check successful': (r) => r.status === 200,
    'response time < 1s': (r) => r.timings.duration < 1000,
    'response has capacity data': (r) => {
      try {
        const body = JSON.parse(r.body);
        return body.data?.capacity !== undefined;
      } catch {
        return false;
      }
    },
  });
  return response;
}
export function testListEvents() {
  const response = http.get(
    `${BASE_URL}/api/v1/events?page=1&page_size=10`,
    { headers: { 'Authorization': `Bearer ${JWT_TOKEN}` } }
  );
  check(response, {
    'list events successful': (r) => r.status === 200,
    'response time < 1s': (r) => r.timings.duration < 1000,
    'response has events': (r) => {
      try {
        const body = JSON.parse(r.body);
        return body.data && Array.isArray(body.data);
      } catch {
        return false;
      }
    },
  });
  return response;
}
export function testJoinWaitlist() {
  const eventId = EVENTS[Math.floor(Math.random() * EVENTS.length)];
  const quantity = Math.floor(Math.random() * 2) + 1; 
  const payload = {
    requested_qty: quantity,
  };
  const response = http.post(
    `${BASE_URL}/api/v1/events/${eventId}/waitlist`,
    JSON.stringify(payload),
    { headers }
  );
  check(response, {
    'waitlist request successful': (r) => r.status === 201 || r.status === 400,
    'response time < 1s': (r) => r.timings.duration < 1000,
  });
  return response;
}
export default function () {
  const scenario = Math.random();
  if (scenario < 0.4) {
    testBooking();
  } else if (scenario < 0.6) {
    testEventCapacity();
  } else if (scenario < 0.8) {
    testListEvents();
  } else {
    testJoinWaitlist();
  }
  sleep(Math.random() * 2 + 0.5); 
}
export function setup() {
  console.log('Starting load test...');
  console.log(`Base URL: ${BASE_URL}`);
  console.log(`JWT Token: ${JWT_TOKEN ? 'Provided' : 'Not provided'}`);
  const healthResponse = http.get(`${BASE_URL}/api/v1/test/token`);
  if (healthResponse.status !== 200) {
    console.error('API health check failed. Make sure the server is running.');
    return false;
  }
  console.log('API health check passed.');
  return true;
}
export function teardown(data) {
  console.log('Load test completed.');
}
