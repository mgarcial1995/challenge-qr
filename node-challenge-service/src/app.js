require("dotenv").config();
const express = require("express");
const cors = require("cors");
const { calculateStats } = require("./stats");

const app = express();
const auth = require("./middleware/auth");

app.use(cors());
app.use(express.json());

app.get("/health", (req, res) => {
  res.json({ status: "ok" });
});

app.post("/api/v1/stats", auth, (req, res) => {

  console.log("Incoming body:", req.body); // <- 👈 NUEVA LÍNEA

  const { q, r } = req.body;

  if (!Array.isArray(q) || !Array.isArray(r)) {
    console.log("Invalid body received:", req.body); // 👈 NUEVA
    return res.status(400).json({ message: "q and r matrices are required" });
  }

  try {
    const stats = calculateStats(q, r);
    return res.status(200).json(stats);
  } catch (err) {
    console.error("Error calculating stats:", err.message);
    return res.status(400).json({ message: err.message });
  }
});

const PORT = process.env.PORT || 3000;
app.listen(PORT, () => {
  console.log(`Node stats service listening on port ${PORT}`);
});
