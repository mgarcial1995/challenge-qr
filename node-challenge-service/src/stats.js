function flattenMatrices(q, r) {
  const values = [];

  const pushMatrix = (m) => {
    if (!Array.isArray(m)) return;
    for (const row of m) {
      for (const v of row) {
        if (typeof v === "number" && !Number.isNaN(v)) {
          values.push(v);
        }
      }
    }
  };

  pushMatrix(q);
  pushMatrix(r);

  return values;
}

function isDiagonal(matrix) {
  if (!Array.isArray(matrix) || matrix.length === 0) return false;
  const rows = matrix.length;
  const cols = matrix[0].length;
  if (rows !== cols) return false;

  const tol = 1e-9;
  for (let i = 0; i < rows; i++) {
    for (let j = 0; j < cols; j++) {
      if (i !== j && Math.abs(matrix[i][j]) > tol) {
        return false;
      }
    }
  }
  return true;
}

function calculateStats(q, r) {
  const values = flattenMatrices(q, r);
  if (values.length === 0) {
    throw new Error("No numeric values found in matrices");
  }

  let max = values[0];
  let min = values[0];
  let sum = 0;

  for (const v of values) {
    if (v > max) max = v;
    if (v < min) min = v;
    sum += v;
  }

  const avg = sum / values.length;

  return {
    maxValue: max,
    minValue: min,
    totalSum: sum,
    average: avg,
    diagonalMatrix: {
      Q: isDiagonal(q),
      R: isDiagonal(r),
    },
  };
}

module.exports = {
  calculateStats,
  isDiagonal,
};
