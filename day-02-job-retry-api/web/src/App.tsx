import { JobCard } from "./JobCard";
import { SubmitForm } from "./SubmitForm";
import type { Job } from "./types";
import { useJobs } from "./useJobs";

function summary(jobs: Job[]) {
  const done = jobs.filter((job) => job.status === "SUCCEEDED").length;
  const failed = jobs.filter((job) => job.status === "FAILED").length;
  const active = jobs.length - done - failed;
  return `${done} đã xong, ${failed} thất bại, ${active} đang xử lý.`;
}

export function App() {
  const { jobs, offline, refresh } = useJobs();

  return (
    <main>
      <header>
        <h1>Gửi job và thử lại</h1>
        <p>
          Lỗi tạm thời được tự thử lại, với thời gian chờ tăng dần và số lần có
          giới hạn.
        </p>
      </header>

      <div role="alert">
        {offline && (
          <p className="banner">
            Mất kết nối với máy chủ. Trang đang tự kết nối lại.
          </p>
        )}
      </div>

      <div className="layout">
        <SubmitForm offline={offline} onSubmitted={refresh} />
        <section className="panel" aria-labelledby="jobs-title">
          <h2 id="jobs-title">Các job gần đây</h2>
          {jobs === null ? (
            !offline && <p role="status">Đang tải dữ liệu…</p>
          ) : jobs.length === 0 ? (
            <p className="empty">
              Chưa có job nào. Chọn một kết quả rồi gửi job đầu tiên.
            </p>
          ) : (
            <>
              <p role="status">{summary(jobs)}</p>
              <ul className="jobs">
                {jobs.map((job) => (
                  <JobCard
                    key={job.id}
                    job={job}
                    offline={offline}
                    onRetried={refresh}
                  />
                ))}
              </ul>
            </>
          )}
        </section>
      </div>
    </main>
  );
}
