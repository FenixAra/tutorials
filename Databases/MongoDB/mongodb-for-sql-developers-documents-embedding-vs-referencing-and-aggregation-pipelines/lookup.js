// mongosh version of the join query. Run: mongosh blog lookup.js
const rows = db.posts.aggregate([
  { $match: { tags: "mongodb" } },
  { $sort: { published_at: -1 } },
  { $lookup: { from: "authors", localField: "author_id", foreignField: "_id", as: "author" } },
  { $unwind: "$author" },
  { $project: { _id: 0, title: 1, author: "$author.name", comments: { $size: "$comments" } } }
]).toArray();
printjson(rows);
