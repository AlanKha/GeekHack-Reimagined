'use client';

import { useMe } from '@/lib/api/hooks';
import { useRouter } from 'next/navigation';
import { useEffect } from 'react';
import { Skeleton } from '@/components/common/Skeleton';
import { Alert, AlertDescription, AlertTitle } from '@/components/Alert';

const ProfilePage = () => {
  const { data: user, isLoading, error } = useMe();
  const router = useRouter();

  useEffect(() => {
    if (!isLoading && !user) {
      router.push('/auth/login');
    }
  }, [user, isLoading, router]);

  if (isLoading || !user) {
    return (
      <div className="space-y-4">
        <Skeleton className="h-8 w-1/4" />
        <Skeleton className="h-4 w-1/2" />
        <Skeleton className="h-4 w-1/2" />
      </div>
    );
  }

  if (error) {
    return (
      <Alert variant="destructive">
        <AlertTitle>Error</AlertTitle>
        <AlertDescription>
          {error.message ||
            'Could not load your profile. Please try again later.'}
        </AlertDescription>
      </Alert>
    );
  }

  return (
    <div className="space-y-4">
      <h1 className="text-3xl font-bold">Your Profile</h1>
      <p className="text-lg">Username: {user.username}</p>
      <p className="text-lg">Role: {user.role}</p>
      <p className="text-lg">
        Member since: {new Date(user.joined_at).toLocaleDateString()}
      </p>
      <p className="text-lg">
        Posts: {user.post_count} | Threads: {user.thread_count}
      </p>
    </div>
  );
};

export default ProfilePage;
