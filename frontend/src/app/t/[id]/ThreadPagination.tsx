'use client';

import { useRouter } from 'next/navigation';
import Pagination from '@/components/common/Pagination';

interface ThreadPaginationProps {
  currentPage: number;
  totalPages: number;
  threadId: number;
}

export default function ThreadPagination({
  currentPage,
  totalPages,
  threadId,
}: ThreadPaginationProps) {
  const router = useRouter();

  if (totalPages <= 1) return null;

  const handlePageChange = (page: number) => {
    router.push(`/t/${threadId}?page=${page}`);
  };

  return (
    <Pagination
      currentPage={currentPage}
      totalPages={totalPages}
      onPageChange={handlePageChange}
    />
  );
}
