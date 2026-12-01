// Run: mongosh shorty mongo.js
db.links.drop();
db.links.insertOne({
  code: "go-docs",
  url: "https://go.dev/doc/",
  owner_id: 1,
  settings: { utm: { source: "blog" }, expires: ISODate("2027-01-01") },
  created_at: new Date()
});
db.links.createIndex({ code: 1 }, { unique: true });
db.links.createIndex({ owner_id: 1, created_at: -1 });
printjson(db.links.findOne({ code: "go-docs" }, { _id: 0, url: 1 }));
printjson(db.links.find({ "settings.utm.source": "blog" }, { _id: 0, code: 1 }).toArray());
