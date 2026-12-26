export function Outage({ message }: { message: string }) {
  return (
    <div className="panel mx-auto mt-12 max-w-xl p-6" role="alert">
      <h1 className="text-xl font-semibold">This page could not be loaded</h1>
      <p className="mt-2">{message} Wait a moment, then reload the page.</p>
    </div>
  );
}
