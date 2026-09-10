// [LLM Hub BEGIN: 模型排序单元格组件] -- LLM Hub
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useRef, useState } from 'react'

import { api } from '@/lib/api'

import { modelsQueryKeys } from '../lib/query-keys'

export function SortOrderCell({
  id,
  sortOrder,
}: {
  id: number
  sortOrder: number
}) {
  const queryClient = useQueryClient()
  const [value, setValue] = useState(sortOrder)
  const savedRef = useRef(sortOrder)

  const mutation = useMutation({
    mutationFn: (newOrder: number) =>
      api.put('/api/models/?sort_order_only=true', {
        id,
        sort_order: newOrder,
      }),
    onSuccess: (_data, newOrder) => {
      savedRef.current = newOrder
      queryClient.invalidateQueries({ queryKey: modelsQueryKeys.lists() })
    },
    onError: () => {
      setValue(savedRef.current)
    },
  })

  function commit() {
    if (value !== savedRef.current) {
      mutation.mutate(value)
    }
  }

  return (
    <input
      type='number'
      min={0}
      step={10}
      value={value}
      onChange={(e) => setValue(Number(e.target.value))}
      onBlur={commit}
      onKeyDown={(e) => {
        if (e.key === 'Enter') {
          e.currentTarget.blur()
        }
      }}
      className='hover:border-border focus:border-ring focus:bg-background w-16 rounded border border-transparent bg-transparent px-1.5 py-0.5 text-right font-mono text-xs tabular-nums transition-colors outline-none'
      aria-label='Sort order'
    />
  )
}
// [LLM Hub END: 模型排序单元格组件] -- LLM Hub
