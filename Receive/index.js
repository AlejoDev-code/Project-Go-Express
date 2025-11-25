const express = require('express');
const app = express();
app.use(express.json());

function stats(matrix) {
  const flat = matrix.flat();
  const sum = flat.reduce((a, b) => a + b, 0);
  const mean = sum / flat.length;
  const min = Math.min(...flat);
  const max = Math.max(...flat);
  const variance = flat.reduce((a, b) => a + (b - mean) ** 2, 0) / flat.length;
  const stddev = Math.sqrt(variance);
  return { sum, mean, min, max, stddev };
}

app.post('/stats', (req, res) => {
  const { matrix } = req.body;
  if (!matrix) return res.status(400).json({ error: 'Matrix required' });
  res.json(stats(matrix));
});

app.listen(3000, () => console.log('Node API escuchando en :3000'));
