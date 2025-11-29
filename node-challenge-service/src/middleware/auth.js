const jwt = require("jsonwebtoken");

module.exports = function (req, res, next) {
  const header = req.headers["authorization"];
  if (!header) {
    return res.status(401).json({ error: "missing authorization header" });
  }

  const token = header.split(" ")[1];
  if (!token) {
    return res.status(401).json({ error: "missing token" });
  }

  try {
    const secret = process.env.JWT_SECRET || "supersecret123";
    jwt.verify(token, secret);
    next();
  } catch (err) {
    return res.status(401).json({ error: "invalid token" });
  }
};
