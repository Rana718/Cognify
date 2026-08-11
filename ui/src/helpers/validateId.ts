const OBJECT_ID = /^[a-f\d]{24}$/i;

export const isValidId = (id: string | null | undefined): boolean =>
  Boolean(id && OBJECT_ID.test(id));
