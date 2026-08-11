import api from "@/lib/api/client";

export async function getNotificationsService() {
  try {
    const relativePath = `/api/notifications`;
    const url = `${relativePath}`;
    const { data } = await api.get(url);
    if (!data.success) throw new Error(data.message);
    return data.data;
  } catch (error) {
    console.error(
      "[getNotificationsService] Failed to get all notifications: ",
      error,
    );
  }
}

export async function markNotificationReadService(notificationId: string) {
  try {
    const relativePath = `/api/notifications/${notificationId}`;
    const url = `${relativePath}`;
    const { data } = await api.patch(url);
    if (!data.success) throw new Error(data.message);
    return data.data;
  } catch (error) {
    console.error(
      "[markNotificationReadService] Failed to mark notification as read: ",
      error,
    );
  }
}

export async function markAllNotificationReadService() {
  try {
    const relativePath = `/api/notifications/mark-all`;
    const url = `${relativePath}`;
    const { data } = await api.patch(url);
    if (!data.success) throw new Error(data.message);
    return data.data;
  } catch (error) {
    console.error(
      "[markNotificationReadService] Failed to mark all notification as read: ",
      error,
    );
  }
}
