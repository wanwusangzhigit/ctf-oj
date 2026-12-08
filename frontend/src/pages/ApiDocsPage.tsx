import i18n from '@/locales/i18n';
import { useQuery } from '@tanstack/react-query';
import { Spinner } from '@/components/ui';
import { getOpenAPIDocument, type OpenAPIOperation } from '@/api/openapi';
import { cn } from '@/lib/utils';

const METHOD_STYLE: Record<string, string> = {
  get: 'text-moss',
  post: 'text-amber',
  put: 'text-ink',
  patch: 'text-ink',
  delete: 'text-oxblood',
};

type GroupedOperation = { path: string; method: string; op: OpenAPIOperation };

export function ApiDocsPage() {
  const doc = useQuery({
    queryKey: ['openapi'],
    queryFn: getOpenAPIDocument,
    staleTime: 600_000,
  });

  const groups = new Map<string, GroupedOperation[]>();
  for (const [path, methods] of Object.entries(doc.data?.paths ?? {})) {
    for (const [method, op] of Object.entries(methods)) {
      const tag = op.tags?.[0] ?? 'meta';
      if (!groups.has(tag)) groups.set(tag, []);
      groups.get(tag)!.push({ path, method, op });
    }
  }
  const tags = [...groups.keys()].sort((a, b) => a.localeCompare(b));

  return (
    <div className="max-w-5xl mx-auto px-4 sm:px-6 py-10 sm:py-14">
      <header className="border-t-2 border-ink pt-6">
        <p className="font-mono text-2xs text-ink-3">@api</p>
        <h1 className="mt-2 text-3xl font-semibold tracking-tightest">{i18n.t('API 文档')}</h1>
        <p className="mt-3 max-w-prose text-sm text-ink-3">
          {i18n.t('此文档由后端路由表实时生成，始终与当前部署的接口一致。所有接口返回统一的 {{v0}} 响应体。', { v0: '{ code, data, message }' })}
        </p>
        <p className="mt-1 font-mono text-2xs text-ink-3">
          OpenAPI {doc.data?.openapi} · {Object.keys(doc.data?.paths ?? {}).length} {i18n.t('条路径')}
        </p>
      </header>

      {doc.isLoading ? (
        <div className="mt-10 flex justify-center">
          <Spinner className="h-5 w-5 text-ink-3" />
        </div>
      ) : doc.isError ? (
        <p className="mt-10 text-sm text-ink-3">{i18n.t('无法加载 API 文档。')}</p>
      ) : (
        <div className="mt-10 space-y-10">
          {tags.map((tag) => (
            <section key={tag}>
              <h2 className="border-b border-rule pb-2 text-base font-semibold capitalize">{tag}</h2>
              <ul className="divide-y divide-rule">
                {groups.get(tag)!.map(({ path, method, op }) => (
                  <li key={`${method}:${path}`} className="py-3 flex flex-col sm:flex-row sm:items-start gap-2 sm:gap-4">
                    <span className={cn('w-16 shrink-0 font-mono text-2xs uppercase', METHOD_STYLE[method] ?? 'text-ink-3')}>
                      {method}
                    </span>
                    <div className="min-w-0 flex-1">
                      <div className="font-mono text-sm break-all">{path}</div>
                      {(op.parameters?.length ?? 0) > 0 && (
                        <div className="mt-1 text-2xs text-ink-3">
                          {i18n.t('路径参数')}: {op.parameters!.map((p) => p.name).join(', ')}
                        </div>
                      )}
                      <div className="mt-1 text-2xs text-ink-3 break-all">{op.summary}</div>
                    </div>
                    <span className="font-mono text-2xs text-ink-3 shrink-0">
                      {Object.keys(op.responses).length} {i18n.t('种响应')}
                    </span>
                  </li>
                ))}
              </ul>
            </section>
          ))}
        </div>
      )}
    </div>
  );
}
