import { createFileRoute } from '@tanstack/react-router'

import { ModelFamilyPage } from '@/features/model-families'

export const Route = createFileRoute('/claude-api')({
  component: () => <ModelFamilyPage path='/claude-api' />,
})
