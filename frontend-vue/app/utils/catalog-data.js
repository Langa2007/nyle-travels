function normalizeCatalogKey(value) {
  return String(value || '')
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
    .replace(/[^a-z0-9]/g, '')
}

export function catalogRows(value, key) {
  const data = value?.data?.data ?? value?.data ?? value
  if (Array.isArray(data)) return data
  return Array.isArray(data?.[key]) ? data[key] : []
}

export function mergeCatalogImages(items, imageSources) {
  return items.map((item) => {
    if (item.featured_image || item.image) return item

    const itemKeys = [item.slug, item.name].map(normalizeCatalogKey).filter(Boolean)
    const source = imageSources.find((candidate) => {
      const sourceKeys = [candidate.slug, candidate.name].map(normalizeCatalogKey).filter(Boolean)
      return sourceKeys.some((sourceKey) => itemKeys.some((itemKey) => (
        sourceKey === itemKey
        || (Math.min(sourceKey.length, itemKey.length) >= 4
          && (sourceKey.startsWith(itemKey) || itemKey.startsWith(sourceKey)))
      )))
    })
    const image = source?.featured_image || source?.image
    return image ? { ...item, featured_image: image } : item
  })
}
