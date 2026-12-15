import { createFileRoute } from '@tanstack/react-router'

import { ModelFamilyPage } from '@/features/model-families'

export const Route = createFileRoute('/gemini-api')({
  component: () => <ModelFamilyPage path='/gemini-api' />,
})
