import { Suspense } from "react";
import { ProjectForm } from "@/features/projects/form";
import { Loading } from "@/shared/ui";

export default async function Page({ params }: { params: Promise<{ projectId: string }> }) {
  const { projectId } = await params;
  return (
    <Suspense fallback={<Loading />}>
      <ProjectForm projectId={projectId} />
    </Suspense>
  );
}
