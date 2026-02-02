'use client';

import { useRouter } from 'next/navigation';
import Pagination from '@/components/common/Pagination';

interface CategoryPaginationProps {
  currentPage: number;
  totalPages: number;
  slug: string;
}

export default function CategoryPagination({
  currentPage,
  totalPages,
  slug,
}: CategoryPaginationProps) {
  const router = useRouter();

  if (totalPages <= 1) return null;

  const handlePageChange = (page: number) => {
    router.push(`/c/${slug}?page=${page}`);
  };

  return (
    <Pagination
      currentPage={currentPage}
      totalPages={totalPages}
      onPageChange={handlePageChange}
    />
  );
}
