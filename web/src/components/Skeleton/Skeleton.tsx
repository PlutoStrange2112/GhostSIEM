import styles from './Skeleton.module.css'

interface SkeletonTableProps {
  rows?: number
  cols?: number
}

export function SkeletonTable({ rows = 5, cols = 5 }: SkeletonTableProps) {
  const widths = ['70%', '55%', '45%', '60%', '40%']
  return (
    <table style={{ width: '100%', borderCollapse: 'collapse' }}>
      <tbody>
        {Array.from({ length: rows }, (_, i) => (
          <tr key={i}>
            {Array.from({ length: cols }, (_, j) => (
              <td key={j} style={{ padding: '12px 14px', borderBottom: '1px solid var(--gt-border)' }}>
                <div
                  className={styles.skel}
                  style={{ width: widths[(i + j) % widths.length] }}
                />
              </td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  )
}
