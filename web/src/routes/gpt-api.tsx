import { createFileRoute } from '@tanstack/react-router'

import { ModelFamilyPage } from '@/features/model-families'

export const Route = createFileRoute('/gpt-api')({
  component: () => <ModelFamilyPage path='/gpt-api' />,
})
