import i18n from '@/locales/i18n';
import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Eye, EyeOff, Heart, Trash2 } from 'lucide-react';
import { Button, Card, CardBody, Input, Spinner, Textarea, useConfirm, useToast } from '@/components/ui';
import { Markdown } from '@/components/Markdown';
import {
  createWriteup,
  deleteWriteup,
  listWriteups,
  toggleWriteupLike,
  updateWriteup,
} from '@/api/writeup';
import { relativeTime } from '@/lib/utils';
import { useAuthStore } from '@/stores/auth';
import { hasPermission } from '@/lib/permissions';
import { ApiClientError } from '@/api/client';

export function WriteupsPanel({
  challengeId,
  competitionId,
  solved,
}: {
  challengeId: number;
  competitionId?: number;
  solved: boolean;
}) {
  const qc = useQueryClient();
  const toast = useToast();
  const confirm = useConfirm();
  const user = useAuthStore((s) => s.user);
  const [title, setTitle] = useState('');
  const [content, setContent] = useState('');
  const [sort, setSort] = useState<'newest' | 'oldest' | 'hot'>('newest');

  const list = useQuery({
    queryKey: ['writeups', challengeId, competitionId ?? 0, sort],
    queryFn: () => listWriteups(challengeId, competitionId, sort),
    staleTime: 30_000,
    enabled: !!user,
  });

  const createMut = useMutation({
    mutationFn: () =>
      createWriteup(challengeId, { title, contentMd: content }, competitionId),
    onSuccess: () => {
      setTitle('');
      setContent('');
      qc.invalidateQueries({ queryKey: ['writeups', challengeId, competitionId ?? 0] });
      toast.success(i18n.t('Writeup 已发布'));
    },
    onError: (err) =>
      toast.error(err instanceof ApiClientError ? err.message : i18n.t('发布失败')),
  });

  const toggleMut = useMutation({
    mutationFn: (w: { id: number; isPublished: boolean }) =>
      updateWriteup(w.id, { isPublished: !w.isPublished }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['writeups', challengeId, competitionId ?? 0] }),
    onError: (err) =>
      toast.error(err instanceof ApiClientError ? err.message : i18n.t('操作失败')),
  });

  const delMut = useMutation({
    mutationFn: (id: number) => deleteWriteup(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['writeups', challengeId, competitionId ?? 0] });
      toast.success(i18n.t('已删除'));
    },
    onError: (err) =>
      toast.error(err instanceof ApiClientError ? err.message : i18n.t('删除失败')),
  });

  const likeMut = useMutation({
    mutationFn: (id: number) => toggleWriteupLike(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['writeups', challengeId, competitionId ?? 0] }),
    onError: (err) =>
      toast.error(err instanceof ApiClientError ? err.message : i18n.t('操作失败')),
  });

  if (!user) return null;

  return (
    <Card>
      <CardBody className="space-y-5">
        <div className="flex items-start justify-between gap-3">
          <div>
            <h3 className="text-base font-semibold">Writeup</h3>
            <p className="text-2xs text-ink-3 mt-0.5">
              {i18n.t('解题后可发布题解，其他解题者可见。')}
            </p>
          </div>
          <select
            value={sort}
            onChange={(e) => setSort(e.target.value as 'newest' | 'oldest' | 'hot')}
            aria-label={i18n.t('题解排序')}
            className="h-8 px-2 bg-paper border border-rule rounded-sm text-sm shrink-0"
          >
            <option value="newest">{i18n.t('最新发布')}</option>
            <option value="oldest">{i18n.t('最早发布')}</option>
            <option value="hot">{i18n.t('最多点赞')}</option>
          </select>
        </div>

        {solved && (
          <form
            onSubmit={(e) => {
              e.preventDefault();
              if (!title.trim() || !content.trim()) return;
              createMut.mutate();
            }}
            className="space-y-2"
          >
            <Input
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder={i18n.t('标题')}
            />
            <Textarea
              rows={4}
              value={content}
              onChange={(e) => setContent(e.target.value)}
              placeholder={i18n.t('解题思路（Markdown）')}
            />
            <div className="flex justify-end">
              <Button
                type="submit"
                size="sm"
                loading={createMut.isPending}
                disabled={!title.trim() || !content.trim()}
              >
                {i18n.t('发布')}
              </Button>
            </div>
          </form>
        )}

        {list.isLoading ? (
          <Spinner className="h-4 w-4 text-ink-3" />
        ) : (list.data?.length ?? 0) === 0 ? (
          <p className="text-sm text-ink-3">
            {solved ? i18n.t('还没有 Writeup。') : i18n.t('解出题目后可查看 Writeup。')}
          </p>
        ) : (
          <ul className="border-t border-rule">
            {list.data!.map((w) => {
              const canEdit = hasPermission(user, 'challenge.manage') || user.id === w.author.id;
              return (
                <li key={w.id} className="py-4 border-b border-rule space-y-2">
                  <div className="flex items-center gap-2 flex-wrap">
                    <span className="font-medium text-sm">{w.title}</span>
                    {!w.isPublished && <span className="font-mono text-2xs text-ink-3">{i18n.t('未发布')}</span>}
                    <span className="font-mono text-2xs text-ink-3">
                      {w.author.username} · {relativeTime(w.createdAt)}
                    </span>
                    <button
                      type="button"
                      onClick={() => likeMut.mutate(w.id)}
                      disabled={likeMut.isPending}
                      aria-label={w.liked ? i18n.t('取消点赞') : i18n.t('点赞')}
                      className={`inline-flex items-center gap-1 h-7 px-2 text-2xs rounded-sm border ${
                        w.liked
                          ? 'border-accent text-accent'
                          : 'border-rule text-ink-3 hover:bg-paper-2'
                      }`}
                    >
                      <Heart className={`h-3 w-3 ${w.liked ? 'fill-current' : ''}`} />
                      {w.likeCount}
                    </button>
                    {canEdit && (
                      <span className="ml-auto flex items-center gap-1">
                        <button
                          type="button"
                          onClick={() => toggleMut.mutate({ id: w.id, isPublished: w.isPublished })}
                          className="inline-flex items-center gap-1 h-7 px-2 text-2xs text-ink-3 hover:bg-paper-2 rounded-sm"
                        >
                          {w.isPublished ? <EyeOff className="h-3 w-3" /> : <Eye className="h-3 w-3" />}
                          {w.isPublished ? i18n.t('隐藏') : i18n.t('公开')}
                        </button>
                        <button
                          type="button"
                          onClick={async () => {
                            const ok = await confirm({
                              title: i18n.t('删除 Writeup'),
                              description: i18n.t('这篇 Writeup 将被删除，无法恢复。'),
                              confirmText: i18n.t('删除'),
                            });
                            if (ok) delMut.mutate(w.id);
                          }}
                          className="inline-flex items-center gap-1 h-7 px-2 text-2xs text-ink-3 hover:text-danger hover:bg-paper-2 rounded-sm"
                        >
                          <Trash2 className="h-3 w-3" />
                        </button>
                      </span>
                    )}
                  </div>
                  <div className="max-w-prose">
                    <Markdown>{w.contentMd}</Markdown>
                  </div>
                </li>
              );
            })}
          </ul>
        )}
      </CardBody>
    </Card>
  );
}
