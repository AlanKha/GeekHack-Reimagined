'use client';

import { useActionState } from 'react';
import { createThread } from '@/app/actions';
import type { Category } from '@/lib/api/types';
import { idle } from '@/lib/form-state';
import { Editor } from './editor';
import { Field, FieldError, FormMessage, Submit } from './form-parts';

export function NewThreadForm({
  categories,
  selected,
}: {
  categories: readonly Pick<Category, 'slug' | 'name'>[];
  selected: string;
}) {
  const [state, action] = useActionState(createThread, idle);
  const category = state.values?.category ?? selected;
  const error = state.fields?.category;
  return (
    <form action={action} className="space-y-5">
      <div>
        <label htmlFor="category" className="mb-1.5 block font-medium">
          Category
        </label>
        <select
          // React resets forms after an action and forgets a select's default, so start it afresh.
          key={category}
          id="category"
          name="category"
          className="field"
          defaultValue={category}
          required
          aria-invalid={error ? true : undefined}
          aria-describedby={error ? 'category-error' : undefined}
        >
          <option value="">Choose a category</option>
          {categories.map(({ slug, name }) => (
            <option key={slug} value={slug}>
              {name}
            </option>
          ))}
        </select>
        <FieldError id="category-error" message={error} />
      </div>
      <Field
        name="title"
        label="Title"
        required
        minLength={3}
        maxLength={140}
        defaultValue={state.values?.title}
        error={state.fields?.title}
      />
      <Editor
        id="content"
        label="Message"
        defaultValue={state.values?.content}
        error={state.fields?.content}
      />
      <FormMessage state={state} />
      <Submit pendingLabel="Posting">Post thread</Submit>
    </form>
  );
}
