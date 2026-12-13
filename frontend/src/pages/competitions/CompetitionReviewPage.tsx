import i18n from '@/locales/i18n';
import { Link } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { Spinner } from '@/components/ui';
import { getCompetitionReview } from '@/api/competition';
import { formatTime } from '@/lib/utils';
import { useCompetitionOutlet } from './CompetitionLayout';

export function CompetitionReviewPage() {
  const { competition: c } = useCompetitionOutlet();
  const review = useQuery({
    queryKey: ['competition-review', c.id],
    queryFn: () => getCompetitionReview(c.id),
    staleTime: 60_000,
  });

  return (
    <section className="space-y-5">
      <div>
        <h2 className="text-base font-semibold text-ink">{i18n.t('赛后复盘')}</h2>
        <p className="text-2xs text-ink-3 mt-1">
          {i18n.t('回顾本场赛事中你的解题记录，并把赛题转入练习模式重做。')}
        </p>
      </div>

      {review.isLoading ? (
        <Spinner className="h-4 w-4 text-ink-3" />
      ) : review.isError ? (
        <p className="text-sm text-ink-3">{i18n.t('无法加载复盘数据。')}</p>
      ) : (
        <>
          <div className="grid grid-cols-2 gap-3">
            <div className="border border-rule rounded-sm p-3">
              <div className="text-2xs text-ink-3">{i18n.t('赛事总分')}</div>
              <div className="text-2xl font-semibold tabular-nums">
                {review.data?.totalCompetitionScore ?? 0}
              </div>
            </div>
            <div className="border border-rule rounded-sm p-3">
              <div className="text-2xs text-ink-3">{i18n.t('练习总分')}</div>
              <div className="text-2xl font-semibold tabular-nums">
                {review.data?.totalPracticeScore ?? 0}
              </div>
            </div>
          </div>

          {(review.data?.items.length ?? 0) === 0 ? (
            <p className="text-sm text-ink-3">{i18n.t('本场赛事没有绑定赛题。')}</p>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm border-collapse">
                <thead>
                  <tr className="border-b border-rule text-left text-2xs text-ink-3">
                    <th className="py-2 pr-3 font-normal">{i18n.t('赛题')}</th>
                    <th className="py-2 pr-3 font-normal">{i18n.t('赛事成绩')}</th>
                    <th className="py-2 pr-3 font-normal">{i18n.t('练习成绩')}</th>
                    <th className="py-2 font-normal" />
                  </tr>
                </thead>
                <tbody>
                  {review.data!.items.map((item) => (
                    <tr key={item.challengeId} className="border-b border-rule">
                      <td className="py-3 pr-3">
                        <div className="font-medium">{item.title}</div>
                        <div className="text-2xs text-ink-3">
                          {[item.categoryName, i18n.t('难度 {{v0}}', { v0: item.difficulty })]
                            .filter(Boolean)
                            .join(' · ')}
                        </div>
                      </td>
                      <td className="py-3 pr-3 tabular-nums">
                        {item.competitionSolved ? (
                          <span className="text-moss">
                            +{item.competitionScore}
                            <span className="block text-2xs text-ink-3">
                              {item.competitionSolvedAt ? formatTime(item.competitionSolvedAt) : ''}
                            </span>
                          </span>
                        ) : (
                          <span className="text-ink-3">—</span>
                        )}
                      </td>
                      <td className="py-3 pr-3 tabular-nums">
                        {item.practiceSolved ? (
                          <span className="text-amber">
                            +{item.practiceScore}
                            <span className="block text-2xs text-ink-3">
                              {item.practiceSolvedAt ? formatTime(item.practiceSolvedAt) : ''}
                            </span>
                          </span>
                        ) : (
                          <span className="text-ink-3">—</span>
                        )}
                      </td>
                      <td className="py-3 text-right">
                        <Link
                          to={`/challenges/${item.challengeId}`}
                          className="text-amber hover:no-underline"
                        >
                          {item.practiceSolved ? i18n.t('重做') : i18n.t('去练习')}
                        </Link>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </>
      )}
    </section>
  );
}
