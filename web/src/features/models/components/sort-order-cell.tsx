// [LLM Hub BEGIN: 模型排序单元格组件] -- LLM Hub
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Input } from '@/components/ui/input'
import { api } from '@/lib/api'

import { modelsQueryKeys } from '../lib/query-keys'

type SortOrderCellProps = {
  id: number
  sortOrder: number
}

export function SortOrderCell(props: SortOrderCellProps) {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [value, setValue] = useState(props.sortOrder)
  const savedRef = useRef(props.sortOrder)

  const mutation = useMutation({
    mutationFn: (newOrder: number) =>
      api.put('/api/models/?sort_order_only=true', {
        id: props.id,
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
    <Input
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
      className='hover:border-border focus-visible:bg-background h-6 w-16 rounded border-transparent px-1.5 py-0.5 text-right font-mono text-xs tabular-nums md:text-xs'
      aria-label={t('Sort Order')}
    />
  )
}
// [LLM Hub END: 模型排序单元格组件] -- LLM Hub
