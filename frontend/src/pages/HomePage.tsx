import { useHomeBlocks } from '../api/queries'
import { HomeSection } from '../components/home/HomeSection'
import { StatePanel } from '../components/ui/StatePanel'
import { useDocumentTitle } from '../lib/useDocumentTitle'

export function HomePage() {
  useDocumentTitle()
  const blocks = useHomeBlocks()

  return (
    <div className="flex flex-col gap-12">
      <h1 className="sr-only">Key Market home</h1>

      {blocks.isPending && <StatePanel variant="loading" title="Loading sections…" />}
      {blocks.isError && (
        <StatePanel
          variant="error"
          title="Homepage sections could not load."
          description="Check your connection and try again."
          onRetry={() => void blocks.refetch()}
        />
      )}
      {blocks.data?.length === 0 && <StatePanel variant="empty" title="The homepage has no sections yet." />}
      {blocks.data?.map((block) => <HomeSection key={block.key} meta={block} />)}
    </div>
  )
}
