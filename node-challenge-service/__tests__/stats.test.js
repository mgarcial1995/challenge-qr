const request = require("supertest");
const app = require("../src/app");

describe("POST /stats", () => {
  const token = require("jsonwebtoken").sign({}, "supersecret123");

  it("should return statistics", async () => {
    const response = await request(app)
      .post("/api/v1/stats")
      .set("Authorization", "Bearer " + token)
      .send({
        q: [[1, 0], [0, 1]],
        r: [[1, 2], [0, 1]]
      });

    expect(response.statusCode).toBe(200);
    expect(response.body).toHaveProperty("maxValue");
    expect(response.body).toHaveProperty("minValue");
  });

  it("should return 401 without token", async () => {
    const response = await request(app)
      .post("/api/v1/stats")
      .send({ q: [], r: [] });

    expect(response.statusCode).toBe(401);
  });
});
