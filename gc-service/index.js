const SteamUser = require("steam-user");
const NodeCS2 = require("node-cs2");

const user = new SteamUser();
const cs2 = new NodeCS2(user);

user.logOn({
  accountName: "mariovlv1",
  password: "221211ab0A$$",
});

user.on("loggedOn", () => {
  user.gamesPlayed([730]); // CS2/CS:GO app ID
});

user.on("appLaunched", (appid) => {
  if (appid == 730) {
    cs2.helloGC();
  }
});

cs2.on("connectedToGC", async () => {
  // Inspect an item
  const item = await cs2.inspectItem(
    "76561198057249394",
    "2569415699",
    "7115007497",
  );
  console.log("Item:", item);
});
