import { env } from "node:process";
import fc from "fast-check";

const numRuns = Number(env.PBT_RUNS ?? 100);
if (!Number.isSafeInteger(numRuns) || numRuns < 1) {
  throw new Error("PBT_RUNS must be a positive integer");
}

const seed = env.PBT_SEED === undefined ? undefined : Number(env.PBT_SEED);
if (seed !== undefined && !Number.isSafeInteger(seed)) {
  throw new Error("PBT_SEED must be an integer");
}
if (env.PBT_PATH && seed === undefined) {
  throw new Error("PBT_PATH requires PBT_SEED");
}

fc.configureGlobal({
  numRuns,
  seed,
  ...(env.PBT_PATH && { path: env.PBT_PATH }),
});

export default fc;
