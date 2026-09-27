const express = require("express");
const app = express();
app.use(express.json());
const CAPACITY = 5;
const REFILL_RATE = 1; 
const buckets = new Map();
// function tokenBucket(req, res, next) {
//     const key = req.ip;
//     const now = Date.now();
//     let bucket = buckets.get(key);
//     if (!bucket) {
//         bucket = {
//             tokens: CAPACITY,
//             lastRefill: now
//         };
//     }
//     const elapsed = (now - bucket.lastRefill) / 1000;
//     bucket.tokens = Math.min(
//         CAPACITY,
//         bucket.tokens + elapsed * REFILL_RATE
//     );
//     bucket.lastRefill = now;
//     if (bucket.tokens >= 1) {
//         bucket.tokens -= 1;
//         buckets.set(key, bucket);
//         res.set("X-RateLimit-Limit", CAPACITY);
//         res.set(
//             "X-RateLimit-Remaining",
//             Math.floor(bucket.tokens)
//         );
//         next();
//     } else {
//         const waitTime =
//             (1 - bucket.tokens) / REFILL_RATE;
//         res.set(
//             "Retry-After",
//             Math.ceil(waitTime)
//         );
//         buckets.set(key, bucket);
//         return res.status(429).json({
//             message: "Too many requests"
//         });
//     }
// }
app.get("/api/data", tokenBucket, (req, res) => {
    res.json({
        message: "Request successful"
    });
});
app.listen(3000, () => {
    console.log("Server running on port 3000");
});
