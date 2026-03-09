const fs = require("fs");
const path = require("path");
const axios = require("axios");
const { exec } = require("child_process");
const SteamUser = require("steam-user");
const NodeCS2 = require("node-cs2");

console.log("Starting script...");

const user = new SteamUser();
const cs2 = new NodeCS2(user);

user.on("error", (err) => {
  console.error("Steam error:", err);
});

cs2.on("error", (err) => {
  console.error("CS2 error:", err);
});

// Login details taken from your index.js
user.logOn({
  accountName: "mariovlv1",
  password: "221211ab0A$$",
});

user.on("loggedOn", () => {
  console.log("Logged into Steam");
  user.gamesPlayed([730]);
});

user.on("appLaunched", (appid) => {
  if (appid == 730) {
    console.log("CS2 launched, connecting to GC...");
    cs2.helloGC();
  }
});

cs2.on("connectedToGC", async () => {
  console.log("Connected to CS2 GC!");
  try {
    const shareCode = "CSGO-6S24a-ubMNM-vZtDV-fshLf-L5WwP";
    console.log(`Requesting match details for ${shareCode}...`);

    // We must wait for the matchList event, as requestGame doesn't return a promise in older structures
    // Let's wrap it in a promise
    const matchData = await new Promise((resolve) => {
      cs2.once("matchList", (matches, data) => {
        resolve(data);
      });
      cs2.requestGame(shareCode);
    });
    console.log("Match details received!");

    // Find the demo URL in the protobuf structure
    let demoUrl = null;
    const matches = matchData.matches || (matchData.matchid ? [matchData] : []);

    for (const match of matches) {
      // Historical MM games typically store the demo link here
      if (match.roundstatsall && match.roundstatsall.length > 0) {
        demoUrl = match.roundstatsall[match.roundstatsall.length - 1].map;
        if (demoUrl) break;
      }
      if (match.round_stats_history && match.round_stats_history.length > 0) {
        demoUrl =
          match.round_stats_history[match.round_stats_history.length - 1].map;
        if (demoUrl) break;
      }
    }

    if (!demoUrl) {
      console.log(
        "Could not find demo URL in match data. Here is the data shape:",
      );
      console.log(JSON.stringify(matchData, null, 2));
      process.exit(1);
    }

    console.log(`Found demo URL: ${demoUrl}`);
    const demoFileName = path.basename(new URL(demoUrl).pathname);
    const demoFilePath = path.join(__dirname, demoFileName);

    console.log(`Downloading demo to ${demoFilePath}...`);
    const writer = fs.createWriteStream(demoFilePath);

    try {
      const response = await axios({
        url: demoUrl,
        method: "GET",
        responseType: "stream",
      });

      response.data.pipe(writer);

      await new Promise((resolve, reject) => {
        writer.on("finish", resolve);
        writer.on("error", reject);
      });

      console.log("Download complete.");
    } catch (downloadErr) {
      if (downloadErr.response) {
        console.error(
          `\nFailed to download demo. Valve server responded with status: ${downloadErr.response.status}`,
        );
        console.error(
          "This is usually a temporary issue with Valve's replay servers (e.g. 502 Bad Gateway) or the demo has expired.",
        );
      } else {
        console.error("\nFailed to download demo:", downloadErr.message);
      }
      process.exit(1);
    }

    // The demo file is usually a .dem.bz2 file. demoinfocs-golang can parse .dem.
    // Assuming 'demoinfocs' is an executable built from the markus-wa/demoinfocs-golang library
    // or another parser in your environment PATH.
    console.log("Parsing demo file...");
    const cmd = `demoinfocs "${demoFilePath}"`;
    console.log(`Running: ${cmd}`);

    exec(cmd, (error, stdout, stderr) => {
      if (error) {
        console.error(`\nError executing parser: ${error.message}`);
        console.log(
          "If you are using demoinfocs-golang, ensure the compiled binary is in your PATH.",
        );
        console.log(
          "Alternatively, if you meant a Node-based parser, you can import and run it here on the downloaded file.",
        );
      } else {
        console.log(`Parser output:\n${stdout}`);
      }
      process.exit(0);
    });
  } catch (err) {
    console.error("Error during GC request:", err);
    process.exit(1);
  }
});
