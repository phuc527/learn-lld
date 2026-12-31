import { useState } from "react";
import type { Draft, Notify } from "./App";
import { post, setFollow } from "./api";
import { Composer } from "./Composer";
import { Feed } from "./Feed";
import { People } from "./People";
import type { Person, Posted, Strategy } from "./types";
import { useFeed } from "./useFeed";
import type { usePeople } from "./usePeople";

interface Props {
  viewer: string;
  people: ReturnType<typeof usePeople>;
  draft: Draft;
  onDraft: (draft: Draft) => void;
  revision: number;
  /** Gọi sau mỗi lệnh ghi, kể cả khi lỗi: lệnh có thể đã chạy trên server. */
  onWritten: () => void;
  notify: Notify;
}

export function Home(props: Props) {
  const { viewer, people, onDraft, onWritten, notify } = props;
  const [strategy, setStrategy] = useState<Strategy>("pull");
  const [writes, setWrites] = useState<Posted["writes"] | null>(null);
  const feed = useFeed(viewer, strategy, props.revision);
  // Có tên, vì kết quả có thể về sau khi đã đổi sang người khác.
  const name = people.everyone.find((p) => p.id === viewer)?.name ?? viewer;

  async function submit() {
    const { text } = props.draft;
    onDraft({ text, sending: true });
    try {
      const posted = await post(viewer, text.trim());
      onDraft({ text: "", sending: false });
      setWrites(posted.writes);
      notify(`Đã đăng tweet của ${name}.`);
    } catch (error) {
      onDraft({ text, sending: false });
      notify(
        `Chưa đăng được tweet của ${name}. ${(error as Error).message}`,
        true,
      );
    }
    onWritten();
  }

  async function follow(person: Person) {
    const verb = person.following ? "bỏ follow" : "follow";
    try {
      const list = await setFollow(viewer, person.id, !person.following);
      people.save(viewer, list);
      notify(`Đã ${verb} ${person.name}.`);
    } catch (error) {
      notify(
        `Chưa ${verb} ${person.name} được. ${(error as Error).message}`,
        true,
      );
      void people.load();
    }
    onWritten();
  }

  return (
    <div className="layout">
      <div className="column">
        <Composer
          draft={props.draft}
          onText={(text) => onDraft({ text, sending: false })}
          onSubmit={submit}
        />
        <Feed
          viewer={viewer}
          state={feed}
          strategy={strategy}
          onStrategy={setStrategy}
          writes={writes}
          notify={notify}
        />
      </div>
      <People viewer={viewer} state={people} onFollow={follow} />
    </div>
  );
}
