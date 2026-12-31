module dispatcher {
  pure val runs = Set(1, 2, 3)
  pure val limit = 2
  pure val idle = 0

  // One Dispatch loop can prepare a run while earlier workers finish.
  var preparing: int
  var claimed: Set[int]
  var workers: int -> int
  var slots: int

  action init = all {
    preparing' = idle,
    claimed' = Set(),
    workers' = runs.mapBy(_ => 0),
    slots' = limit,
  }

  // A new poll takes a snapshot. Running rows can overlap local claims.
  action poll(running: int): bool = all {
    preparing == idle,
    slots' = limit - running - claimed.size(),
    claimed' = claimed,
    workers' = workers,
    preparing' = idle,
  }

  action claim(id: int): bool = all {
    preparing == idle,
    slots > 0,
    not(claimed.contains(id)),
    preparing' = id,
    claimed' = claimed.union(Set(id)),
    workers' = workers,
    slots' = slots,
  }

  action reject = all {
    preparing != idle,
    claimed' = claimed.exclude(Set(preparing)),
    preparing' = idle,
    workers' = workers,
    slots' = slots,
  }

  action launch = all {
    preparing != idle,
    workers' = workers.set(preparing, workers.get(preparing) + 1),
    preparing' = idle,
    claimed' = claimed,
    slots' = slots - 1,
  }

  action finish(id: int): bool = all {
    workers.get(id) > 0,
    workers' = workers.set(id, workers.get(id) - 1),
    claimed' = claimed.exclude(Set(id)),
    preparing' = preparing,
    slots' = slots,
  }

  action step = {
    nondet id = runs.oneOf()
    nondet running = 0.to(limit).oneOf()
    any { poll(running), claim(id), reject, launch, finish(id) }
  }

  val exclusive = runs.forall(id =>
    workers.get(id) + (if (preparing == id) 1 else 0) <= 1)
  val ownership = claimed == runs.filter(id => preparing == id or workers.get(id) > 0)
  val capacity = claimed.size() <= limit

  // Witnesses keep disabled launch or cleanup paths from passing vacuously.
  run fullCapacityTest = init
    .then(claim(1)).then(launch)
    .then(claim(2)).then(launch)
    .expect(slots == 0 and claimed == Set(1, 2))

  run retryTest = init
    .then(claim(1)).then(reject)
    .then(claim(1)).then(launch)
    .then(claim(2)).then(finish(1)).then(launch)
    .expect(claimed == Set(2) and workers.get(2) == 1)

  run snapshotTest = init
    .then(claim(1)).then(launch)
    .then(poll(1)).expect(slots == 0)
    .then(finish(1)).expect(slots == 0)
    .then(poll(0)).expect(slots == limit)
}
