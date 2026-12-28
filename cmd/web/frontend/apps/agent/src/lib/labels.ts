export const labels = {
  en: {
    services: { switchService: "Switch service", checking: "Checking…", unavailable: "Unavailable", retry: "Check again", },
    home: "All Tasks", project: "Project", task: "Task",
    navigation: "Navigation", path: "Breadcrumb", theme: "Dark mode", language: "Language",
    loading: "Loading tasks…", error: "Could not load projects and tasks.", retry: "Retry",
    empty: "No tasks yet.", noMatch: "No matching tasks.", missing: "Project not found.",
    search: "Search by task name", state: "State", all: "All states",
    schedule: "Schedule", once: "Once", latest: "Last result", next: "Next run",
    never: "Never run", pending: "No completed runs", none: "No next run",
    enabled: "Enabled", disabled: "Disabled", idle: "Idle", completed: "Completed",
    queued: "Queued", running: "Running", succeeded: "Succeeded", failed: "Failed",
    timed_out: "Timed out", cancelled: "Cancelled", interrupted: "Interrupted", skipped: "Skipped",
  },
  ja: {
    services: { switchService: "サービスを切り替え", checking: "確認中…", unavailable: "利用できません", retry: "再確認", },
    home: "すべてのタスク", project: "プロジェクト", task: "タスク",
    navigation: "ナビゲーション", path: "パンくず", theme: "ダークモード", language: "言語",
    loading: "タスクを読み込み中…", error: "プロジェクトとタスクを取得できませんでした。", retry: "再試行",
    empty: "タスクはありません。", noMatch: "条件に一致するタスクはありません。", missing: "プロジェクトが見つかりません。",
    search: "タスク名で検索", state: "状態", all: "すべての状態",
    schedule: "スケジュール", once: "単発", latest: "前回結果", next: "次回実行",
    never: "未実行", pending: "終了した実行なし", none: "次回なし",
    enabled: "有効", disabled: "無効", idle: "待機中", completed: "完了",
    queued: "実行待ち", running: "実行中", succeeded: "成功", failed: "失敗",
    timed_out: "タイムアウト", cancelled: "キャンセル", interrupted: "中断", skipped: "スキップ",
  },
};

export type Language = keyof typeof labels;
