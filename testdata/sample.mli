(** A stack that doesn't change. *)

type 'a t

exception Empty

val empty : 'a t
val push : 'a -> 'a t -> 'a t

(** Raises {!Empty} if there's nothing in it. *)
val pop : 'a t -> 'a * 'a t
